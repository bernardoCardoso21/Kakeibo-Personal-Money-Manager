// Runs the home install for real, as its own Compose project, so it never touches a real install.
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { after, before, describe, test } from 'node:test';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const PROJECT = 'kakeibo-smoke';
const PORT = '18088';
const base = `http://127.0.0.1:${PORT}`;

const compose = (args, env, cwd = root) =>
  spawnSync(
    'docker',
    ['compose', '-p', PROJECT, '-f', 'docker-compose.install.yml', ...args],
    { cwd, encoding: 'utf8', env: { ...process.env, ...env } },
  );
const get = (url, accept) =>
  fetch(base + url, { headers: { accept }, redirect: 'manual' });

describe('containers', () => {
  const dir = mkdtempSync(path.join(tmpdir(), 'kakeibo-containers-'));
  const envFile = path.join(dir, 'settings.env');
  const env = { KAKEIBO_PORT: PORT, KAKEIBO_ENV_FILE: envFile };

  before(() => {
    writeFileSync(
      envFile,
      [
        "OWNER_EMAIL='owner@smoke.test'",
        "OWNER_PASSWORD='smoke-password'",
        `JWT_SECRET='${'a'.repeat(64)}'`,
        `JOB_SECRET='${'b'.repeat(64)}'`,
        '',
      ].join('\n'),
    );
    const up = compose(['up', '-d', '--build', '--wait'], env);
    assert.equal(up.status, 0, up.stderr);
  });
  after(() => {
    compose(['down', '-v', '--remove-orphans'], env);
    rmSync(dir, { recursive: true, force: true });
  });

  test('pages and API share paths', async () => {
    const page = await get('/transactions', 'text/html');
    assert.equal(page.status, 200);
    assert.match(await page.text(), /<div id="root">/);

    const api = await get('/transactions', 'application/json');
    assert.equal(api.status, 401);
    assert.match(
      api.headers.get('content-type'),
      /^application\/problem\+json/,
    );
  });

  test('the browser never reuses an API response as a page', async () => {
    const api = await get('/transactions', 'application/json');
    assert.equal(api.headers.get('cache-control'), 'no-store');
  });

  test('deep links load the app', async () => {
    const page = await get('/reports?period=month', 'text/html');
    assert.equal(page.status, 200);
    assert.match(await page.text(), /<div id="root">/);
  });

  test('API is healthy', async () => {
    const health = await get('/healthz', '*/*');
    assert.deepEqual(await health.json(), { status: 'ok' });
  });

  test('only web is published, and only on this computer', () => {
    const ps = compose(['ps', '--format', 'json'], env);
    const published = ps.stdout
      .trim()
      .split('\n')
      .map((line) => JSON.parse(line))
      .flatMap((c) =>
        (c.Publishers ?? [])
          .filter((p) => p.PublishedPort)
          .map((p) => `${c.Service} ${p.URL}:${p.PublishedPort}`),
      );
    assert.deepEqual(published, [`web 127.0.0.1:${PORT}`]);
  });
});
