// Runs the home install for real, as its own Compose project, so it never touches a real install.
import assert from 'node:assert/strict';
import { execFile } from 'node:child_process';
import {
  cpSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  statSync,
  writeFileSync,
} from 'node:fs';
import { createServer } from 'node:net';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { after, before, describe, test } from 'node:test';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

const run = (file, args, { cwd = root, env = {} } = {}) =>
  new Promise((resolve) => {
    const child = execFile(
      file,
      args,
      {
        cwd,
        env: { ...process.env, ...env },
        maxBuffer: 64 * 1024 * 1024,
        timeout: 300_000,
        windowsHide: true,
      },
      (error, stdout, stderr) =>
        resolve({
          status: error ? (error.code ?? 1) : 0,
          stdout,
          output: stdout + stderr,
        }),
    );
    child.stdin.end();
  });
const composeFor =
  (project) =>
  (args, env, cwd = root) =>
    run(
      'docker',
      ['compose', '-p', project, '-f', 'docker-compose.install.yml', ...args],
      { cwd, env },
    );

describe('home install', { concurrency: true }, () => {
  describe('containers', { concurrency: 1 }, () => {
    const PORT = '18088';
    const compose = composeFor('kakeibo-smoke');
    const get = (url, accept) =>
      fetch(`http://127.0.0.1:${PORT}${url}`, {
        headers: { accept },
        redirect: 'manual',
      });
    const dir = mkdtempSync(path.join(tmpdir(), 'kakeibo-containers-'));
    const envFile = path.join(dir, 'settings.env');
    const env = { KAKEIBO_PORT: PORT, KAKEIBO_ENV_FILE: envFile };

    before(async () => {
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
      const up = await compose(['up', '-d', '--build', '--wait'], env);
      assert.equal(up.status, 0, up.output);
    });
    after(async () => {
      await compose(['down', '-v', '--remove-orphans'], env);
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

    test('the browser never reuses a page as an API response', async () => {
      for (const url of ['/', '/transactions', '/recurring']) {
        const page = await get(url, 'text/html');
        assert.equal(page.headers.get('cache-control'), 'no-cache', url);
      }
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

    test('only web is published, and only on this computer', async () => {
      const ps = await compose(['ps', '--format', 'json'], env);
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

  describe('start and stop scripts', { concurrency: 1 }, () => {
    // Per system, so a Windows run and a Linux container run on one computer don't collide.
    const PORT = process.platform === 'win32' ? '18089' : '18090';
    const PROJECT = `kakeibo-smoke-scripts-${process.platform}`;
    const EMAIL = 'ana@smoke.test';
    const PASSWORD = 'pa$$ word#1';
    const useCmd = process.platform === 'win32' && !process.env.KAKEIBO_TEST_SH;

    const parent = mkdtempSync(path.join(tmpdir(), 'kakeibo-scripts-'));
    const dir = path.join(parent, 'kakeibo smoke test');
    const envFile = path.join(dir, '.env.install');
    const backups = path.join(dir, 'backups');
    const settings = {
      KAKEIBO_PROJECT: PROJECT,
      KAKEIBO_PORT: PORT,
      KAKEIBO_EMAIL: EMAIL,
      KAKEIBO_PASSWORD: PASSWORD,
      KAKEIBO_NO_BROWSER: '1',
    };
    const script = (name, env = {}) =>
      useCmd
        ? run('cmd.exe', ['/d', '/c', `.\\${name}.cmd`], {
            cwd: dir,
            env: { ...settings, ...env },
          })
        : run('bash', [`${name}.sh`], {
            cwd: dir,
            env: { ...settings, MSYS_NO_PATHCONV: '1', ...env },
          });
    const dumps = () =>
      existsSync(backups)
        ? readdirSync(backups).filter((f) => f.startsWith(`${PROJECT}-`))
        : [];
    const api = async (method, url, { token, body } = {}) =>
      fetch(`http://127.0.0.1:${PORT}${url}`, {
        method,
        headers: {
          accept: 'application/json',
          'content-type': 'application/json',
          ...(token && { authorization: `Bearer ${token}` }),
        },
        body: body && JSON.stringify(body),
      });
    const signIn = async () => {
      const res = await api('POST', '/auth/login', {
        body: { email: EMAIL, password: PASSWORD },
      });
      assert.equal(res.status, 200);
      return (await res.json()).accessToken;
    };

    before(async () => {
      const files = await run('git', ['ls-files', '-co', '--exclude-standard']);
      for (const file of files.stdout.trim().split('\n')) {
        if (/^(graphify-out|apps\/mobile|docs)\//.test(file)) continue;
        if (existsSync(path.join(root, file)))
          cpSync(path.join(root, file), path.join(dir, file));
      }
    });
    after(async () => {
      if (!existsSync(envFile)) writeFileSync(envFile, '');
      await composeFor(PROJECT)(['down', '-v', '--remove-orphans'], {}, dir);
      rmSync(parent, { recursive: true, force: true });
    });

    test('stop before any start', async () => {
      const r = await script('stop');
      assert.equal(r.status, 0, r.output);
      assert.match(r.output, /nothing to stop/i);
    });

    test('Docker not running', async () => {
      const r = await script('start', { DOCKER_HOST: 'tcp://127.0.0.1:1' });
      assert.equal(r.status, 1, r.output);
      assert.match(r.output, /Docker Desktop/);
      assert.ok(!existsSync(envFile));
    });

    for (const password of ["it's", 'a\\b']) {
      test(`refuses quotes and backslashes: ${password}`, async () => {
        const r = await script('start', { KAKEIBO_PASSWORD: password });
        assert.equal(r.status, 1, r.output);
        assert.match(r.output, /password/i);
        assert.ok(!existsSync(envFile));
      });
    }

    for (const email of [
      'ana',
      'joão@example.pt',
      'ana@example.com.',
      'ana..b@example.com',
      'ana@example.c',
    ]) {
      test(`refuses an email the sign-in form would not accept: ${email}`, async () => {
        const r = await script('start', { KAKEIBO_EMAIL: email });
        assert.equal(r.status, 1, r.output);
        assert.match(r.output, /email/i);
        assert.ok(!existsSync(envFile));
      });
    }

    test('first start creates the account', async () => {
      const r = await script('start');
      assert.equal(r.status, 0, r.output);
      assert.match(r.output, new RegExp(`http://localhost:${PORT}`));
      await signIn();
      assert.equal(dumps().length, 0);
    });

    test('data survives stop and start', async () => {
      const created = await api('POST', '/sources', {
        token: await signIn(),
        body: { name: 'Smoke Bank', kind: 'bank' },
      });
      assert.equal(created.status, 201);

      const stopped = await script('stop');
      assert.equal(stopped.status, 0, stopped.output);
      await assert.rejects(api('GET', '/healthz'));

      const started = await script('start');
      assert.equal(started.status, 0, started.output);
      const list = await api('GET', '/sources', { token: await signIn() });
      assert.match(await list.text(), /Smoke Bank/);
      assert.equal(dumps().length, 1);
      assert.ok(statSync(path.join(backups, dumps()[0])).size > 0);
    });

    test('the restore steps in the install guide bring a backup back', async () => {
      const guide = readFileSync(path.join(root, 'docs/install.md'), 'utf8');
      const section = guide
        .split('### Go back to a backup')[1]
        .split('\n## ')[0];
      const commands = section
        .split('```sh')[1]
        .split('```')[0]
        .trim()
        .split('\n')
        .map((line) =>
          line
            .trim()
            .replace(/backups\/\S+\.dump/, `backups/${dumps()[0]}`)
            .split(' '),
        );
      assert.ok(commands.length >= 5);

      const created = await api('POST', '/sources', {
        token: await signIn(),
        body: { name: 'Added After Backup', kind: 'cash' },
      });
      assert.equal(created.status, 201);

      for (const [file, ...args] of commands) {
        const r = await run(file, args, {
          cwd: dir,
          env: { COMPOSE_PROJECT_NAME: PROJECT },
        });
        assert.equal(r.status, 0, `${args.join(' ')}\n${r.output}`);
      }

      const started = await script('start');
      assert.equal(started.status, 0, started.output);
      const list = await api('GET', '/sources', { token: await signIn() });
      const text = await list.text();
      assert.match(text, /Smoke Bank/);
      assert.doesNotMatch(text, /Added After Backup/);
    });

    test('keeps 20 backups', async () => {
      mkdirSync(backups, { recursive: true });
      for (let i = 10; i < 30; i++)
        writeFileSync(
          path.join(backups, `${PROJECT}-202601${i}-000000.dump`),
          'x',
        );
      const other = path.join(backups, 'kakeibo-20260101-000000.dump');
      writeFileSync(other, 'x');

      const r = await script('start');
      assert.equal(r.status, 0, r.output);
      assert.equal(dumps().length, 20);
      assert.ok(!dumps().includes(`${PROJECT}-20260110-000000.dump`));
      assert.ok(existsSync(other));
    });

    test('missing settings with existing data', async () => {
      cpSync(envFile, path.join(parent, 'saved'));
      rmSync(envFile);
      const r = await script('start');
      assert.equal(r.status, 1, r.output);
      assert.match(r.output, /\.env\.install/);
      assert.ok(!existsSync(envFile));
      cpSync(path.join(parent, 'saved'), envFile);
    });

    test('the lost settings steps in the install guide give access again', async () => {
      const guide = readFileSync(path.join(root, 'docs/install.md'), 'utf8');
      const section = guide.split('### If you lost `.env.install`')[1];
      assert.ok(section, 'the guide has no steps for a lost .env.install');
      const lines = section.split('```text')[1].split('```')[0].trim();
      rmSync(envFile);
      writeFileSync(
        envFile,
        lines
          .split('\n')
          .map((line) => line.trim())
          .join('\r\n'),
      );
      const r = await script('start');
      assert.equal(r.status, 0, r.output);
      await signIn();
    });

    test('port in use', async () => {
      assert.equal((await script('stop')).status, 0);
      const blocker = createServer().listen(Number(PORT), '127.0.0.1');
      await new Promise((resolve) => blocker.once('listening', resolve));
      try {
        const r = await script('start');
        assert.equal(r.status, 1, r.output);
        assert.match(r.output, new RegExp(`port ${PORT}`, 'i'));
      } finally {
        await new Promise((resolve) => blocker.close(resolve));
      }
    });
  });
});
