import {
  createApiClient,
  type ApiClient,
  type Schemas,
} from '@kakeibo/api-client';
import { unwrap } from '@kakeibo/shared';

export type User = Schemas['User'];

export interface Session {
  client: ApiClient;
  getAccessToken(): string | undefined;
  login(email: string, password: string): Promise<User>;
  logout(): Promise<void>;
  bootstrap(): Promise<User | null>;
  onExpired(listener: () => void): () => void;
}

export function createSession({
  baseUrl,
  fetch: baseFetch,
}: {
  baseUrl: string;
  fetch?: typeof globalThis.fetch;
}): Session {
  let accessToken: string | undefined;
  let refreshing: Promise<string | null> | null = null;
  let refreshRejected = false;
  let bootstrapping: Promise<User | null> | null = null;
  const expiredListeners = new Set<() => void>();

  const send = (request: Request) => (baseFetch ?? globalThis.fetch)(request);

  const isAuthRequest = (request: Request) =>
    new URL(request.url).pathname.includes('/auth/');

  function refresh(): Promise<string | null> {
    refreshing ??= (async () => {
      try {
        const response = await send(
          new Request(`${baseUrl}/auth/refresh`, {
            method: 'POST',
            credentials: 'include',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ client: 'web' }),
          }),
        );
        if (response.status === 401 || response.status === 403) {
          refreshRejected = true;
          accessToken = undefined;
          return null;
        }
        if (!response.ok) return null;
        refreshRejected = false;
        const data = (await response.json()) as Schemas['TokenResponse'];
        accessToken = data.accessToken;
        return accessToken;
      } catch {
        return null;
      } finally {
        refreshing = null;
      }
    })();
    return refreshing;
  }

  async function authFetch(request: Request): Promise<Response> {
    const retry = request.clone();
    const response = await send(request);
    if (response.status !== 401 || isAuthRequest(request)) return response;
    const token = await refresh();
    if (!token) {
      if (refreshRejected) expiredListeners.forEach((listener) => listener());
      return response;
    }
    retry.headers.set('Authorization', `Bearer ${token}`);
    return send(retry);
  }

  const client = createApiClient({
    baseUrl,
    getAccessToken: () => accessToken,
    fetch: (input, init) =>
      authFetch(
        input instanceof Request && !init ? input : new Request(input, init),
      ),
  });

  const loadUser = () => unwrap(client.GET('/me'));

  return {
    client,
    getAccessToken: () => accessToken,
    async login(email, password) {
      const token = await unwrap(
        client.POST('/auth/login', {
          body: { email, password, client: 'web' },
        }),
      );
      accessToken = token.accessToken;
      return loadUser();
    },
    async logout() {
      try {
        await client.POST('/auth/logout', { body: { client: 'web' } });
      } finally {
        accessToken = undefined;
      }
    },
    bootstrap() {
      bootstrapping ??= (async () => {
        if (!(await refresh())) return null;
        try {
          return await loadUser();
        } catch {
          return null;
        }
      })();
      return bootstrapping;
    },
    onExpired(listener) {
      expiredListeners.add(listener);
      return () => expiredListeners.delete(listener);
    },
  };
}
