import { spawnSync } from 'node:child_process';
import path from 'node:path';
import { readInput } from './read-input.mjs';
import { repoRelative, root } from './paths.mjs';

const input = await readInput();
const file = input.tool_input?.file_path ?? '';
const rel = repoRelative(file);
if (rel.includes('/generated/') || rel.startsWith('server/internal/gen/'))
  process.exit(0);

const prettier = path.join(
  root,
  'node_modules',
  'prettier',
  'bin',
  'prettier.cjs',
);
let cmd;
if (file.endsWith('.go')) cmd = ['gofumpt', ['-w', file]];
else if (/\.(ts|tsx|json|md)$/.test(file))
  cmd = [process.execPath, [prettier, '--write', file]];
if (cmd) {
  const r = spawnSync(cmd[0], cmd[1], { cwd: root, encoding: 'utf8' });
  if (r.error || r.status !== 0)
    console.error(`format: ${r.error?.message ?? r.stderr}`);
}
