import { cpSync, mkdtempSync, mkdirSync, renameSync, rmSync, existsSync, chmodSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { spawnSync } from 'node:child_process';

export const NODE_VERSION = '26.13.1';
const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const targets = { 'darwin/arm64': ['darwin', 'arm64'], 'darwin/amd64': ['darwin', 'x64'], 'windows/amd64': ['win32', 'x64'], 'linux/amd64': ['linux', 'x64'] };
const runtimeModules = ['session-identity.mjs', 'canvas-turn.mjs', 'request-budget.mjs', 'durable-request-budget.mjs',
  'durable-session-owner.mjs', 'durable-turn-projection.mjs', 'durable-extensions.mjs', 'durable-watch-observer.mjs', 'business-progress.mjs', 'durable-turn-budget.mjs', 'media-content.mjs', 'native-part-store.mjs', 'native-history.mjs', 'skill-resource.mjs', 'active-skills.mjs',
  'operation-bridge.mjs', 'await-business-tasks.mjs', 'timeline-delivery.mjs', 'canvas-read-view.mjs', 'canvas-write-view.mjs', 'session-owner.mjs', 'system-prompt.mjs', 'model-stream-idle.mjs', 'model-transport-error.mjs', 'plan.mjs', 'studio-digest.mjs', 'dispatch-diagnostics.mjs', 'plugin-packages.mjs'];
const sourceFiles = ['server.mjs', 'plugin-host.mjs', ...runtimeModules, 'package.json', 'bun.lock'];

function run(command, args, cwd) {
  const result = spawnSync(command, args, { cwd, encoding: 'utf8', timeout: 180000 });
  if (result.error || result.status !== 0) throw new Error(`${command} failed: ${result.error?.message || result.stderr || result.stdout}`);
  return result.stdout.trim();
}
// Windows runners intermittently reject the directory swap with EPERM/EBUSY while
// Defender or a just-exited child process still holds a handle on the staged tree.
// Retry briefly instead of failing an otherwise complete release build.
function movePath(from, to, attempts = 6) {
  for (let attempt = 1; ; attempt++) {
    try {
      renameSync(from, to);
      return;
    } catch (error) {
      if (attempt >= attempts || !['EPERM', 'EBUSY', 'EACCES'].includes(error.code)) throw error;
      const until = Date.now() + 250 * attempt;
      while (Date.now() < until) { /* synchronous backoff */ }
    }
  }
}
export function verifyRuntime(runtime, target) {
  if (!runtime) throw new Error('LUCKYTV_NODE_RUNTIME is required; release builds cannot use global Node');
  const expected = targets[target];
  if (!expected) throw new Error(`Unsupported agent-host target: ${target}`);
  const node = path.resolve(runtime, expected[0] === 'win32' ? 'node.exe' : 'bin/node');
  if (!existsSync(node)) throw new Error(`Missing bundled Node: ${node}`);
  const actual = JSON.parse(run(node, ['-p', 'JSON.stringify([process.platform,process.arch,process.versions.node])']));
  if (actual.join('/') !== [...expected, NODE_VERSION].join('/')) throw new Error(`Node target/version mismatch: expected ${expected.join('/')} ${NODE_VERSION}, got ${actual.join('/')}`);
  if (expected[0] === 'darwin') {
    const links = run('/usr/bin/otool', ['-L', node]).split('\n').slice(1).map(line => line.trim().split(' ')[0]).filter(Boolean);
    if (links.some(link => !link.startsWith('/usr/lib/') && !link.startsWith('/System/'))) throw new Error(`Bundled Node has non-system dylibs: ${links.join(', ')}`);
  }
  return node;
}

export function bundleNpmRuntime({ runtime, node, target, stage }) {
  const isWindows = target.startsWith('windows/');
  const nodeDir = path.dirname(path.resolve(node));
  const candidates = isWindows
    ? [
        path.resolve(runtime, 'node_modules', 'npm'),
        path.resolve(nodeDir, 'node_modules', 'npm'),
        path.resolve(runtime, 'lib', 'node_modules', 'npm'),
      ]
    : [
        path.resolve(runtime, 'lib', 'node_modules', 'npm'),
        path.resolve(nodeDir, '..', 'lib', 'node_modules', 'npm'),
        path.resolve(runtime, 'node_modules', 'npm'),
      ];
  const srcNpmDir = candidates.find((candidate) => existsSync(path.join(candidate, 'bin', 'npm-cli.js')));
  if (!srcNpmDir) return null;

  const destNpmDir = isWindows
    ? path.join(stage, 'runtime', 'node_modules', 'npm')
    : path.join(stage, 'runtime', 'lib', 'node_modules', 'npm');
  mkdirSync(path.dirname(destNpmDir), { recursive: true });
  cpSync(srcNpmDir, destNpmDir, { recursive: true, dereference: true });
  const destNpmCli = path.join(destNpmDir, 'bin', 'npm-cli.js');
  if (!isWindows && existsSync(destNpmCli)) {
    chmodSync(destNpmCli, 0o755);
    const npmBinWrapper = path.join(stage, 'runtime', 'bin', 'npm');
    mkdirSync(path.dirname(npmBinWrapper), { recursive: true });
    writeFileSync(
      npmBinWrapper,
      '#!/bin/sh\nbasedir=$(dirname "$(echo "$0" | sed -e \'s,\\\\,/,g\')")\nexec "$basedir/node" "$basedir/../lib/node_modules/npm/bin/npm-cli.js" "$@"\n',
      { mode: 0o755 },
    );
    chmodSync(npmBinWrapper, 0o755);
  } else if (isWindows) {
    const srcCmd = path.resolve(runtime, 'npm.cmd');
    const destCmd = path.join(stage, 'runtime', 'npm.cmd');
    if (existsSync(srcCmd)) {
      cpSync(srcCmd, destCmd, { dereference: true });
    } else {
      writeFileSync(destCmd, '@ECHO OFF\r\n"%~dp0node.exe" "%~dp0node_modules\\npm\\bin\\npm-cli.js" %*\r\n');
    }
  }
  return destNpmCli;
}

export function packageAgentHost({ runtime, target, destination, source = path.join(root, 'agent-host'), replace = false }) {
  const node = verifyRuntime(runtime, target);
  if (!destination) throw new Error('agent-host destination is required');
  const destinationPath = path.resolve(destination);
  if (existsSync(destinationPath) && !replace) {
    throw new Error(`Refusing to overwrite existing agent-host: ${destinationPath}; pass --replace for a release build`);
  }
  for (const name of sourceFiles) {
    if (!existsSync(path.join(source, name))) throw new Error(`Missing agent-host source: ${name}`);
  }
  mkdirSync(path.dirname(destinationPath), { recursive: true });
  // Stage on the destination volume so dependency installation and validation
  // never write into the release sidecar. Swap only after every check passes.
  const stage = mkdtempSync(path.join(path.dirname(destinationPath), `.${path.basename(destinationPath)}-`));
  try {
    for (const name of sourceFiles) cpSync(path.join(source, name), path.join(stage, name));
    // Install from the committed lock into a clean tree, never from developer node_modules.
    const bunBin = process.versions.bun ? process.execPath : (process.env.BUN_BIN || 'bun');
    run(bunBin, ['install', '--production', '--frozen-lockfile', '--backend', 'copyfile', '--os', targets[target][0], '--cpu', targets[target][1]], stage);
    const nodeRelative = target.startsWith('windows/') ? 'runtime/node.exe' : 'runtime/bin/node';
    const bundledNode = path.join(stage, nodeRelative);
    mkdirSync(path.dirname(bundledNode), { recursive: true });
    cpSync(node, bundledNode, { dereference: true });
    chmodSync(bundledNode, 0o755);
    bundleNpmRuntime({ runtime, node, target, stage });
    // Resolve precisely the host imports under the shipped Node and shipped dependency tree.
    const imports = ['@earendil-works/pi-coding-agent', '@earendil-works/pi-ai',
      '@earendil-works/pi-durable', '@earendil-works/pi-durable/storage/sqlite/node',
      '@earendil-works/pi-ai/providers/openai', ...runtimeModules.map(name => `./${name}`)];
    run(bundledNode, ['--input-type=module', '-e',
      imports.map(name => `await import(${JSON.stringify(name)});`).join('\n')], stage);
    run(bundledNode, ['--check', 'server.mjs'], stage);
    run(bundledNode, ['--check', 'plugin-host.mjs'], stage);
    const previous = `${stage}.previous`;
    let movedExisting = false;
    try {
      if (existsSync(destinationPath)) {
        movePath(destinationPath, previous);
        movedExisting = true;
      }
      movePath(stage, destinationPath);
    } catch (error) {
      if (movedExisting && existsSync(previous) && !existsSync(destinationPath)) {
        movePath(previous, destinationPath);
      }
      throw error;
    }
    if (movedExisting) rmSync(previous, { recursive: true, force: true });
    console.log(`Packaged agent-host with Node ${NODE_VERSION} for ${target}: ${destinationPath}`);
  } finally {
    rmSync(stage, { recursive: true, force: true });
  }
}

if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    if (!process.versions.bun) throw new Error('Run this packaging helper with Bun');
    const args = process.argv.slice(2).filter((arg) => arg !== '--replace');
    const [target, destination] = args;
    if (destination === '--verify-runtime') verifyRuntime(process.env.LUCKYTV_NODE_RUNTIME, target);
    else packageAgentHost({ runtime: process.env.LUCKYTV_NODE_RUNTIME, target, destination, replace: process.argv.includes('--replace') });
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}
