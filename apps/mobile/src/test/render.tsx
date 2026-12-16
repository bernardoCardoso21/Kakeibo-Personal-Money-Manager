import { createApiClient } from '@kakeibo/api-client';
import { ApiProvider } from '@kakeibo/shared';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render } from '@testing-library/react-native';
import type { ReactElement } from 'react';

export type Route = (request: Request) => unknown | Promise<unknown>;

export interface FakeApi {
  calls: Array<{
    method: string;
    path: string;
    query: Record<string, string>;
    body: unknown;
  }>;
}

const json = (status: number, body: unknown) =>
  new Response(body === undefined ? null : JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

export function fakeFetch(routes: Record<string, Route>, api: FakeApi) {
  return async (input: RequestInfo | URL, init?: RequestInit) => {
    const request = input instanceof Request ? input : new Request(input, init);
    const { pathname, searchParams } = new URL(request.url);
    const text = await request.clone().text();
    api.calls.push({
      method: request.method,
      path: pathname,
      query: Object.fromEntries(searchParams),
      body: text ? JSON.parse(text) : undefined,
    });
    const route = routes[`${request.method} ${pathname}`];
    if (!route)
      return json(404, { title: `No route ${request.method} ${pathname}` });
    const result = await route(request);
    return result instanceof Response ? result : json(200, result);
  };
}

export async function renderWithApi(
  ui: ReactElement,
  routes: Record<string, Route> = {},
) {
  const api: FakeApi = { calls: [] };
  const client = createApiClient({
    baseUrl: 'http://api.test',
    fetch: fakeFetch(routes, api),
  });
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false, gcTime: Infinity },
      mutations: { retry: false, gcTime: Infinity },
    },
  });
  const result = await render(
    <QueryClientProvider client={queryClient}>
      <ApiProvider client={client}>{ui}</ApiProvider>
    </QueryClientProvider>,
  );
  return { ...result, api, queryClient };
}
