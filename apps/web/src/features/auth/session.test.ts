import { http, HttpResponse } from 'msw';
import { describe, expect, it, vi } from 'vitest';
import { API, server } from '@/test/server';
import { createSession } from './session';

const me = {
  id: 'u1',
  email: 'owner@kakeibo.app',
  createdAt: '2026-12-01T00:00:00Z',
};
const token = (accessToken: string) => ({
  accessToken,
  tokenType: 'Bearer',
  expiresIn: 900,
});
const problem = (status: number, title: string) =>
  HttpResponse.json(
    { type: 'about:blank', title, status },
    { status, headers: { 'Content-Type': 'application/problem+json' } },
  );

describe('createSession', () => {
  it('logs in, remembers the token and sends it on later requests', async () => {
    let auth: string | null = null;
    server.use(
      http.post(`${API}/auth/login`, async ({ request }) => {
        expect(await request.json()).toMatchObject({
          email: 'a@b.pt',
          password: 'pw',
          client: 'web',
        });
        return HttpResponse.json(token('t1'));
      }),
      http.get(`${API}/me`, ({ request }) => {
        auth = request.headers.get('Authorization');
        return HttpResponse.json(me);
      }),
    );
    const session = createSession({ baseUrl: API });
    const user = await session.login('a@b.pt', 'pw');
    expect(user.email).toBe('owner@kakeibo.app');
    expect(auth).toBe('Bearer t1');
    expect(session.getAccessToken()).toBe('t1');
  });

  it('rejects a failed login with the server message and does not try to refresh', async () => {
    let refreshes = 0;
    server.use(
      http.post(`${API}/auth/login`, () => problem(401, 'Invalid credentials')),
      http.post(`${API}/auth/refresh`, () => {
        refreshes++;
        return problem(401, 'no');
      }),
    );
    const session = createSession({ baseUrl: API });
    await expect(session.login('a@b.pt', 'bad')).rejects.toMatchObject({
      status: 401,
    });
    expect(refreshes).toBe(0);
  });

  it('refreshes once on a 401 and retries the original request with its body', async () => {
    let refreshes = 0;
    const seen: Array<{ auth: string | null; body: unknown }> = [];
    server.use(
      http.post(`${API}/auth/refresh`, () => {
        refreshes++;
        return HttpResponse.json(token('fresh'));
      }),
      http.post(`${API}/sources`, async ({ request }) => {
        const auth = request.headers.get('Authorization');
        seen.push({ auth, body: await request.json() });
        return auth === 'Bearer fresh'
          ? HttpResponse.json({ id: 's' }, { status: 201 })
          : problem(401, 'expired');
      }),
    );
    const session = createSession({ baseUrl: API });
    const res = await session.client.POST('/sources', {
      body: { name: 'X', kind: 'bank' },
    });
    expect(res.response.status).toBe(201);
    expect(refreshes).toBe(1);
    expect(seen.map((s) => s.auth)).toEqual([null, 'Bearer fresh']);
    expect(seen[1]?.body).toEqual({ name: 'X', kind: 'bank' });
  });

  it('shares one refresh between concurrent 401s', async () => {
    let refreshes = 0;
    const fresh = (request: Request) =>
      request.headers.get('Authorization') === 'Bearer fresh';
    server.use(
      http.post(`${API}/auth/refresh`, async () => {
        refreshes++;
        await new Promise((r) => setTimeout(r, 20));
        return HttpResponse.json(token('fresh'));
      }),
      http.get(`${API}/sources`, ({ request }) =>
        fresh(request)
          ? HttpResponse.json({ items: [] })
          : problem(401, 'expired'),
      ),
      http.get(`${API}/categories`, ({ request }) =>
        fresh(request)
          ? HttpResponse.json({ items: [] })
          : problem(401, 'expired'),
      ),
    );
    const session = createSession({ baseUrl: API });
    const [a, b] = await Promise.all([
      session.client.GET('/sources'),
      session.client.GET('/categories'),
    ]);
    expect(a.response.status).toBe(200);
    expect(b.response.status).toBe(200);
    expect(refreshes).toBe(1);
  });

  it('clears the session and notifies when the refresh fails', async () => {
    server.use(
      http.post(`${API}/auth/refresh`, () => problem(401, 'revoked')),
      http.get(`${API}/sources`, () => problem(401, 'expired')),
    );
    const session = createSession({ baseUrl: API });
    const expired = vi.fn();
    session.onExpired(expired);
    const res = await session.client.GET('/sources');
    expect(res.response.status).toBe(401);
    expect(expired).toHaveBeenCalledTimes(1);
    expect(session.getAccessToken()).toBeUndefined();
  });

  it('keeps the session when the refresh fails for a reason other than rejection', async () => {
    server.use(
      http.post(`${API}/auth/login`, () => HttpResponse.json(token('t1'))),
      http.get(`${API}/me`, () => HttpResponse.json(me)),
      http.post(`${API}/auth/refresh`, () => HttpResponse.error()),
      http.get(`${API}/sources`, () => problem(401, 'expired')),
    );
    const session = createSession({ baseUrl: API });
    await session.login('a@b.pt', 'pw');
    const expired = vi.fn();
    session.onExpired(expired);
    const res = await session.client.GET('/sources');
    expect(res.response.status).toBe(401);
    expect(expired).not.toHaveBeenCalled();
    expect(session.getAccessToken()).toBe('t1');
  });

  it('keeps the session on a 5xx from refresh', async () => {
    server.use(
      http.post(
        `${API}/auth/refresh`,
        () => new HttpResponse(null, { status: 503 }),
      ),
      http.get(`${API}/sources`, () => problem(401, 'expired')),
    );
    const session = createSession({ baseUrl: API });
    const expired = vi.fn();
    session.onExpired(expired);
    await session.client.GET('/sources');
    expect(expired).not.toHaveBeenCalled();
  });

  it('bootstrap restores the user from the refresh cookie, or returns null', async () => {
    server.use(
      http.post(`${API}/auth/refresh`, () => HttpResponse.json(token('t2'))),
      http.get(`${API}/me`, () => HttpResponse.json(me)),
    );
    expect((await createSession({ baseUrl: API }).bootstrap())?.id).toBe('u1');

    server.use(http.post(`${API}/auth/refresh`, () => problem(401, 'none')));
    expect(await createSession({ baseUrl: API }).bootstrap()).toBeNull();
  });

  it('logout clears the token even when the API fails', async () => {
    server.use(
      http.post(`${API}/auth/login`, () => HttpResponse.json(token('t1'))),
      http.get(`${API}/me`, () => HttpResponse.json(me)),
      http.post(
        `${API}/auth/logout`,
        () => new HttpResponse(null, { status: 500 }),
      ),
    );
    const session = createSession({ baseUrl: API });
    await session.login('a@b.pt', 'pw');
    await session.logout();
    expect(session.getAccessToken()).toBeUndefined();
  });
});
