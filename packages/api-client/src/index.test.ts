import { describe, expect, it } from 'vitest';
import { createApiClient } from './index';

function recordingFetch() {
  const requests: Request[] = [];
  const fetch = async (input: Request) => {
    requests.push(input);
    return new Response(
      JSON.stringify({ id: '00000000-0000-0000-0000-000000000001', email: 'a@example.com', createdAt: '2026-12-13T10:00:00Z' }),
      { status: 200, headers: { 'Content-Type': 'application/json' } },
    );
  };
  return { requests, fetch: fetch as unknown as typeof globalThis.fetch };
}

describe('createApiClient', () => {
  it('sends the access token as a bearer header', async () => {
    const rec = recordingFetch();
    const client = createApiClient({ baseUrl: 'http://api.test', fetch: rec.fetch, getAccessToken: async () => 'abc' });

    const { data } = await client.GET('/me');

    expect(data?.email).toBe('a@example.com');
    expect(rec.requests[0]?.url).toBe('http://api.test/me');
    expect(rec.requests[0]?.headers.get('Authorization')).toBe('Bearer abc');
  });

  it('omits the header when there is no token', async () => {
    const rec = recordingFetch();
    const client = createApiClient({ baseUrl: 'http://api.test', fetch: rec.fetch, getAccessToken: () => undefined });

    await client.GET('/me');

    expect(rec.requests[0]?.headers.has('Authorization')).toBe(false);
  });

  it('includes credentials so the refresh cookie is sent', async () => {
    const rec = recordingFetch();
    const client = createApiClient({ baseUrl: 'http://api.test', fetch: rec.fetch });

    await client.POST('/auth/refresh', { body: {} });

    expect(rec.requests[0]?.credentials).toBe('include');
  });

  it('accepts extra middleware for later interceptors', async () => {
    const rec = recordingFetch();
    const client = createApiClient({ baseUrl: 'http://api.test', fetch: rec.fetch });
    client.use({
      onRequest({ request }) {
        request.headers.set('X-Test', '1');
        return request;
      },
    });

    await client.GET('/me');

    expect(rec.requests[0]?.headers.get('X-Test')).toBe('1');
  });
});
