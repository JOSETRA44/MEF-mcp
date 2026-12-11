'use strict';
// Runs with Node's built-in runner, no dependencies: `node --test npm/test/`.
// Builds a throwaway node_modules tree laid out like a real install and runs
// the launcher against a stand-in binary.
const { test } = require('node:test');
const assert = require('node:assert');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

const npmDir = path.join(__dirname, '..');
const scope = Object.keys(require(path.join(npmDir, 'package.json')).optionalDependencies)[0]
  .replace(/-[a-z0-9]+-[a-z0-9]+$/, '');
const posix = process.platform !== 'win32';

function install(t, binaryMode) {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'mef-npm-'));
  t.after(() => fs.rmSync(root, { recursive: true, force: true }));
  const main = path.join(root, 'node_modules', 'mef-mcp', 'bin');
  fs.mkdirSync(main, { recursive: true });
  for (const f of ['launch.js', 'mef-mcp.js', 'mef.js']) {
    fs.copyFileSync(path.join(npmDir, 'bin', f), path.join(main, f));
  }
  const plat = path.join(root, 'node_modules', `${scope}-${process.platform}-${process.arch}`);
  fs.mkdirSync(path.join(plat, 'bin'), { recursive: true });
  fs.writeFileSync(path.join(plat, 'package.json'), '{"name":"platform-stub","version":"0.0.0"}');
  const bin = path.join(plat, 'bin', 'mef-mcp');
  fs.writeFileSync(bin, '#!/bin/sh\necho "stub $*"\nexit 7\n');
  fs.chmodSync(bin, binaryMode);
  return { root, main, bin };
}

test('forwards arguments, stdout and the exit code', { skip: !posix && 'needs a POSIX shell' }, (t) => {
  const { main } = install(t, 0o755);
  const r = spawnSync(process.execPath, [path.join(main, 'mef-mcp.js'), 'a', 'b'], { encoding: 'utf8' });
  assert.strictEqual(r.stdout, 'stub a b\n');
  assert.strictEqual(r.status, 7);
});

// Regression: the 0.2.0 platform tarballs stored the binaries as 0644.
test('runs a binary that was unpacked without the exec bit', { skip: !posix && 'POSIX modes only' }, (t) => {
  const { main, bin } = install(t, 0o644);
  const r = spawnSync(process.execPath, [path.join(main, 'mef-mcp.js'), '--version'], { encoding: 'utf8' });
  assert.strictEqual(r.stderr, '');
  assert.strictEqual(r.stdout, 'stub --version\n');
  assert.strictEqual(r.status, 7);
  assert.ok(fs.statSync(bin).mode & 0o100, 'binary left executable');
});

test('explains a missing platform package', (t) => {
  const { root, main } = install(t, 0o755);
  fs.rmSync(path.join(root, 'node_modules', `${scope}-${process.platform}-${process.arch}`), { recursive: true });
  const r = spawnSync(process.execPath, [path.join(main, 'mef.js')], { encoding: 'utf8' });
  assert.strictEqual(r.status, 1);
  assert.match(r.stderr, /Missing binary package/);
});
