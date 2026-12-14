import { spawnSync } from 'node:child_process';
import path from 'node:path';
import { readInput } from './read-input.mjs';
import { root } from './paths.mjs';

const input = await readInput();
if (input.stop_hook_active) process.exit(0);

const opts = { cwd: path.join(root, 'server'), encoding: 'utf8' };
for (const args of [
  ['build', './...'],
  ['vet', './...'],
]) {
  const r = spawnSync('go', args, opts);
  if (r.error) {
    console.error(`check-fast skipped: cannot run go (${r.error.message})`);
    process.exit(0);
  }
  if (r.status !== 0) {
    console.error((r.stdout ?? '') + (r.stderr ?? ''));
    process.exit(2);
  }
}
