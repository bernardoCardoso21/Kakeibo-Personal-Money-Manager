import { spawnSync } from 'node:child_process';
import { readInput } from './read-input.mjs';

const input = await readInput();
const file = input.tool_input?.file_path ?? '';
const normalized = file.replaceAll(String.fromCharCode(92), '/');
if (normalized.includes('/generated/') || normalized.includes('/internal/gen/'))
  process.exit(0);

let cmd;
if (file.endsWith('.go')) cmd = ['gofumpt', ['-w', file]];
else if (/\.(ts|tsx|json|md)$/.test(file))
  cmd = ['npx', ['--no-install', 'prettier', '--write', file]];
if (cmd)
  spawnSync(cmd[0], cmd[1], {
    stdio: 'ignore',
    shell: process.platform === 'win32',
  });
