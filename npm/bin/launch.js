'use strict';
// Resolves the prebuilt Go binary for this platform and runs it with stdio
// inherited, so the MCP JSON-RPC stream passes through untouched.
//
// Layout (esbuild-style): the main package lists one optional dependency per
// platform; npm installs only the one matching os/cpu, which ships the binary.
const { spawn } = require('child_process');
const path = require('path');
const fs = require('fs');

// npm does not mark files in a dependency executable (only the `bin` entries
// of the package being installed), so the mode recorded in the platform
// tarball is all there is. The 0.2.0 platform tarballs carry mode 0644, so
// spawning the binary fails with EACCES on Linux and macOS; repair the mode
// here so a badly packed tarball cannot break the launcher again. On a read-only install the chmod fails and
// the spawn error below explains what to do.
function ensureExecutable(file) {
  if (process.platform === 'win32') return;
  try {
    fs.accessSync(file, fs.constants.X_OK);
  } catch (_) {
    try {
      fs.chmodSync(file, fs.statSync(file).mode | 0o755);
    } catch (_) {
      // reported by the spawn error handler
    }
  }
}

function resolveBinary(name) {
  const exe = process.platform === 'win32' ? name + '.exe' : name;
  const pkg = `@josetra/mef-mcp-${process.platform}-${process.arch}`;
  try {
    const dir = path.dirname(require.resolve(pkg + '/package.json'));
    const candidate = path.join(dir, 'bin', exe);
    if (fs.existsSync(candidate)) return candidate;
  } catch (_) {
    // platform package not installed; fall through
  }
  throw new Error(
    `Missing binary package ${pkg}. This platform may be unsupported, or optional dependencies were omitted.\n` +
    `Reinstall with: npm install -g mef-mcp --include=optional\n` +
    `Supported: Windows, macOS and Linux on x64/arm64.\n`
  );
}

module.exports = function launch(name) {
  let bin;
  try {
    bin = resolveBinary(name);
  } catch (error) {
    process.stderr.write(`mef-mcp: ${error.message}\n`);
    process.exit(1);
  }
  ensureExecutable(bin);
  const child = spawn(bin, process.argv.slice(2), { stdio: 'inherit', windowsHide: true });
  const signals = ['SIGINT', 'SIGTERM'];
  const handlers = signals.map(signal => () => child.kill(signal));
  signals.forEach((signal, i) => process.on(signal, handlers[i]));
  child.on('error', error => {
    const fix = error.code === 'EACCES' ? ` Make it executable with: chmod +x "${bin}"` : '';
    process.stderr.write(
      `mef-mcp: could not start ${bin} (${error.code || error.message}).${fix}\n`
    );
    process.exit(1);
  });
  child.on('exit', (code, signal) => {
    signals.forEach((s, i) => process.removeListener(s, handlers[i]));
    process.exit(code === null ? (signal === 'SIGINT' ? 130 : signal === 'SIGTERM' ? 143 : 1) : code);
  });
};
