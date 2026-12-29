import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import type { ReactNode } from 'react';
import { afterAll, afterEach, beforeAll, expect, it } from 'vitest';
import { createApiClient } from '@kakeibo/api-client';
import { ApiProvider, useDeleteTransaction, useForecast } from '../index';

const base = 'http://api.test';
const server = setupServer();
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

function setup() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const client = createApiClient({ baseUrl: base });
  return ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>
      <ApiProvider client={client}>{children}</ApiProvider>
    </QueryClientProvider>
  );
}

it('loads the forecast for a number of months and refreshes it when money changes', async () => {
  const seen: string[] = [];
  server.use(
    http.get(`${base}/forecast`, ({ request }) => {
      seen.push(new URL(request.url).searchParams.get('months') ?? '');
      return HttpResponse.json({
        today: '2026-12-14',
        openingBalance: { amountCents: 100, currency: 'EUR' },
        averagedMonths: 0,
        months: [],
      });
    }),
    http.delete(
      `${base}/transactions/:id`,
      () => new HttpResponse(null, { status: 204 }),
    ),
  );
  const { result } = renderHook(
    () => ({ forecast: useForecast(12), del: useDeleteTransaction() }),
    { wrapper: setup() },
  );
  await waitFor(() =>
    expect(result.current.forecast.data?.today).toBe('2026-12-14'),
  );
  expect(seen).toEqual(['12']);
  await act(async () => {
    await result.current.del.mutateAsync('t1');
  });
  await waitFor(() => expect(seen).toEqual(['12', '12']));
});
