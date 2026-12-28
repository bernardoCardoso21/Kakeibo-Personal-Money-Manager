// Starts Postgres, recreates a throwaway database and runs the API against it, so every run starts
// from the same state: empty for E2E, or the demo data when DEMO_MODE=true (the recorded tour).
import { execFileSync, spawn } from 'node:child_process';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

// This script drops the database, so it must never accept the owner's `kakeibo`.
const db = process.env.KAKEIBO_DB ?? 'kakeibo_e2e';
if (!['kakeibo_e2e', 'kakeibo_tour'].includes(db)) {
  console.error(`start-api: refusing to recreate the database "${db}"`);
  process.exit(1);
}

const root = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  '../../..',
);
const env = {
  ...process.env,
  // Built here: `make` exports the DATABASE_URL of the real database.
  DATABASE_URL: `postgres://kakeibo:kakeibo@localhost:5432/${db}?sslmode=disable`,
};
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
psql(`DROP DATABASE IF EXISTS ${db} WITH (FORCE)`);
psql(`CREATE DATABASE ${db}`);

const server = path.join(root, 'server');
const go = (...args) =>
  execFileSync('go', args, { cwd: server, stdio: 'inherit', env });

if (process.env.DEMO_MODE === 'true') {
  go('run', './cmd/migrate', 'up');
  go('run', './cmd/seed');
}

// Run the built binary, not `go run`: killing `go run` can leave its child API holding the port.
const bin = path.join(
  server,
  'bin',
  `api-${db}${process.platform === 'win32' ? '.exe' : ''}`,
);
go('build', '-o', bin, './cmd/api');

const api = spawn(bin, [], { cwd: server, stdio: 'inherit', env });
const stop = () => api.kill();
process.on('SIGINT', stop);
process.on('SIGTERM', stop);
api.on('exit', (code) => process.exit(code ?? 0));
