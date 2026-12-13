import createClient, { type Client, type Middleware } from 'openapi-fetch';
import type { components, paths } from './generated/schema';

export type { components, paths };
export type Schemas = components['schemas'];
export type { Middleware };
export type ApiClient = Client<paths>;

export interface ApiClientOptions {
  baseUrl: string;
  getAccessToken?: () => string | undefined | Promise<string | undefined>;
  fetch?: typeof globalThis.fetch;
}

export function createApiClient({
  baseUrl,
  getAccessToken,
  fetch,
}: ApiClientOptions): ApiClient {
  const client = createClient<paths>({
    baseUrl,
    fetch,
    credentials: 'include',
  });
  if (getAccessToken) {
    client.use({
      async onRequest({ request }) {
        const token = await getAccessToken();
        if (token) request.headers.set('Authorization', `Bearer ${token}`);
        return request;
      },
    });
  }
  return client;
}
