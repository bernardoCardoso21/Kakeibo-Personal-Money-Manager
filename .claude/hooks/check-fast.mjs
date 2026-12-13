import { spawnSync } from 'node:child_process';
import { readInput } from './read-input.mjs';

const input = await readInput();
if (input.stop_hook_active) process.exit(0);

const opts = { cwd: 'server', encoding: 'utf8' };
for (const args of [
  ['build', './...'],
  ['vet', './...'],
]) {
  const r = spawnSync('go', args, opts);
  if (r.status !== 0) {
    console.error((r.stdout ?? '') + (r.stderr ?? ''));
    process.exit(2);
  }
}
