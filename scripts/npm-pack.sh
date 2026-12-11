#!/usr/bin/env sh
# Stages and packs the npm packages of a release from GoReleaser's dist/.
#
#   scripts/npm-pack.sh 0.2.1                         # after `goreleaser release`
#   scripts/npm-pack.sh 0.2.1 0.2.1-snapshot          # after a --snapshot dry run
#
# Leaves one .tgz per package in dist/npm-tgz/, ready for `npm publish <file>`
# (platform packages first, then mef-mcp). Nothing is published here.
set -eu
version="${1:?usage: npm-pack.sh <npm-version> [archive-version]}"
archive_version="${2:-$version}"
cd "$(dirname "$0")/.."

rm -rf dist/npm dist/npm-tgz
go run ./tools/npmstage -version "$version" -archive-version "$archive_version" >/dev/null
mkdir -p dist/npm-tgz
for dir in dist/npm/*/; do
  npm pack "$dir" --pack-destination dist/npm-tgz >/dev/null
done
ls -1 dist/npm-tgz
