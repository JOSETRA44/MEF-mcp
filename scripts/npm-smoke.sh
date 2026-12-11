#!/usr/bin/env sh
# Installs the packed main package plus this machine's platform package into a
# throwaway project and runs both binaries through the npm launcher, the same
# path `npx mef-mcp` takes. Optional dependencies are omitted so the binaries
# under test come from dist/npm-tgz, never from the public registry.
#
#   scripts/npm-smoke.sh 0.2.1          # after scripts/npm-pack.sh
set -eu
version="${1:?usage: npm-smoke.sh <npm-version>}"
repo="$(cd "$(dirname "$0")/.." && pwd)"
platform="$(node -p 'process.platform + "-" + process.arch')"
main_tgz="$repo/dist/npm-tgz/mef-mcp-$version.tgz"
plat_tgz="$(ls "$repo"/dist/npm-tgz/*-mef-mcp-"$platform"-"$version".tgz)"

# The binaries must be executable inside the tarball itself: npm keeps the
# recorded mode for a dependency's files (0.2.0 shipped them as 0644).
for bin in mef mef-mcp; do
  tar -tvzf "$plat_tgz" "package/bin/$bin" | grep -q '^-rwxr-xr-x' \
    || { echo "package/bin/$bin is not 0755 in $plat_tgz" >&2; exit 1; }
done

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
cd "$work"
npm init -y >/dev/null
npm install --omit=optional --no-audit --no-fund "$main_tgz" "$plat_tgz" >/dev/null

got="$(./node_modules/.bin/mef-mcp --version)"
[ "$got" = "mef-mcp $version" ] || { echo "mef-mcp --version: got '$got', want 'mef-mcp $version'" >&2; exit 1; }
got="$(./node_modules/.bin/mef --version)"
[ "$got" = "mef $version" ] || { echo "mef --version: got '$got', want 'mef $version'" >&2; exit 1; }
# An offline command end to end: the manifest lists every MCP tool.
# shellcheck disable=SC2016 # ${...} below is a JavaScript template literal
./node_modules/.bin/mef describe --json | node -e '
  const m = JSON.parse(require("fs").readFileSync(0, "utf8"));
  const tools = m.commands.filter(c => c.mcp_tool).length;
  if (tools < 1) { console.error("describe lists no MCP tools"); process.exit(1); }
  console.log(`npm smoke test ok: ${process.argv[1]}, ${tools} MCP tools`);
' "$platform"
