// Starts Postgres, recreates the e2e database and runs the API against it, so every run starts empty.
import { execFileSync, spawn } from 'node:child_process';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  '../../..',
);
const psql = (sql) =>
  execFileSync(
    'docker',
    [
      'compose',
      'exec',
      '-T',
      'postgres',
      'psql',
      '-U',
      'kakeibo',
      '-d',
      'postgres',
      '-c',
      sql,
    ],
    { cwd: root, stdio: 'inherit' },
  );

execFileSync('docker', ['compose', 'up', '-d', '--wait', 'postgres'], {
  cwd: root,
  stdio: 'inherit',
});
psql('DROP DATABASE IF EXISTS kakeibo_e2e WITH (FORCE)');
psql('CREATE DATABASE kakeibo_e2e');

// Run the built binary, not `go run`: killing `go run` can leave its child API holding the port.
const server = path.join(root, 'server');
const bin = path.join(
  server,
  'bin',
  process.platform === 'win32' ? 'api-e2e.exe' : 'api-e2e',
);
execFileSync('go', ['build', '-o', bin, './cmd/api'], {
  cwd: server,
  stdio: 'inherit',
});

const api = spawn(bin, [], {
  cwd: server,
  stdio: 'inherit',
  env: process.env,
});
const stop = () => api.kill();
process.on('SIGINT', stop);
process.on('SIGTERM', stop);
api.on('exit', (code) => process.exit(code ?? 0));
