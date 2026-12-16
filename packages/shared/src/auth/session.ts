import {
  createApiClient,
  type ApiClient,
  type Schemas,
} from '@kakeibo/api-client';
import { unwrap } from '../hooks/api';

export type User = Schemas['User'];
export type ClientKind = Schemas['ClientKind'];

export class SessionUnavailableError extends Error {
  constructor() {
    super('The server could not be reached to restore the session');
    this.name = 'SessionUnavailableError';
  }
}

export interface TokenStore {
  get(): Promise<string | null>;
  set(token: string): Promise<void>;
  clear(): Promise<void>;
}

export interface Session {
  client: ApiClient;
  getAccessToken(): string | undefined;
  login(email: string, password: string): Promise<User>;
  demoLogin(): Promise<User>;
  logout(): Promise<void>;
  bootstrap(): Promise<User | null>;
  onExpired(listener: () => void): () => void;
}

export function createSession({
  baseUrl,
  fetch: baseFetch,
  client: clientKind = 'web',
  tokenStore,
}: {
  baseUrl: string;
  fetch?: typeof globalThis.fetch;
  client?: ClientKind;
  tokenStore?: TokenStore;
}): Session {
  let accessToken: string | undefined;
  let refreshing: Promise<string | null> | null = null;
  let refreshRejected = false;
  let bootstrapping: Promise<User | null> | null = null;
  const expiredListeners = new Set<() => void>();

  const send = (request: Request) => (baseFetch ?? globalThis.fetch)(request);

  const isAuthRequest = (request: Request) =>
    new URL(request.url).pathname.includes('/auth/');

  async function authBody(): Promise<Schemas['RefreshRequest'] | null> {
    if (!tokenStore) return { client: clientKind };
    const refreshToken = await tokenStore.get();
    return refreshToken ? { client: clientKind, refreshToken } : null;
  }

  async function keep(token: Schemas['TokenResponse']) {
    refreshRejected = false;
    accessToken = token.accessToken;
    if (tokenStore && token.refreshToken)
      await tokenStore.set(token.refreshToken);
  }

  function refresh(): Promise<string | null> {
    refreshing ??= (async () => {
      try {
        const body = await authBody();
        if (!body) return null;
        const response = await send(
          new Request(`${baseUrl}/auth/refresh`, {
            method: 'POST',
            credentials: 'include',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(body),
          }),
        );
        if (response.status === 401 || response.status === 403) {
          refreshRejected = true;
          accessToken = undefined;
          await tokenStore?.clear();
          return null;
        }
        if (!response.ok) return null;
        await keep((await response.json()) as Schemas['TokenResponse']);
        return accessToken ?? null;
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
          body: { email, password, client: clientKind },
        }),
      );
      await keep(token);
      return loadUser();
    },
    async demoLogin() {
      const token = await unwrap(
        client.POST('/auth/demo', { body: { client: clientKind } }),
      );
      await keep(token);
      return loadUser();
    },
    async logout() {
      try {
        const body = await authBody();
        if (body) await client.POST('/auth/logout', { body });
      } finally {
        accessToken = undefined;
        await tokenStore?.clear();
      }
    },
    bootstrap() {
      if (bootstrapping) return bootstrapping;
      const run = (async () => {
        if (!(await refresh())) {
          // A stored token the server never got to judge: offline, not signed out.
          if (tokenStore && !refreshRejected && (await tokenStore.get()))
            throw new SessionUnavailableError();
          return null;
        }
        try {
          return await loadUser();
        } catch {
          return null;
        }
      })();
      bootstrapping = run;
      run.catch(() => {
        if (bootstrapping === run) bootstrapping = null;
      });
      return run;
    },
    onExpired(listener) {
      expiredListeners.add(listener);
      return () => expiredListeners.delete(listener);
    },
  };
}
