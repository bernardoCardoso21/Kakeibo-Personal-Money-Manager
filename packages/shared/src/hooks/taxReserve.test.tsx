import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import type { ReactNode } from 'react';
import { afterAll, afterEach, beforeAll, expect, it } from 'vitest';
import { createApiClient } from '@kakeibo/api-client';
import { ApiProvider, useTaxReserve, useUpdateCategory } from '../index';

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

it('loads the reserve only when enabled and refreshes it when a category changes', async () => {
  let calls = 0;
  const eur = (amountCents: number) => ({ amountCents, currency: 'EUR' });
  server.use(
    http.get(`${base}/tax-reserve`, () => {
      calls++;
      return HttpResponse.json({
        reserve: eur(calls),
        setAside: eur(calls),
        payments: eur(0),
        categories: [],
      });
    }),
    http.patch(`${base}/categories/:id`, () => HttpResponse.json({ id: 'c1' })),
  );
  const { result, rerender } = renderHook(
    ({ enabled }) => ({
      reserve: useTaxReserve({ enabled }),
      update: useUpdateCategory(),
    }),
    { wrapper: setup(), initialProps: { enabled: false } },
  );
  expect(result.current.reserve.fetchStatus).toBe('idle');
  rerender({ enabled: true });
  await waitFor(() =>
    expect(result.current.reserve.data?.reserve.amountCents).toBe(1),
  );
  await act(async () => {
    await result.current.update.mutateAsync({
      id: 'c1',
      tax: { rateBps: 2500, from: '2026-01-01' },
    });
  });
  await waitFor(() =>
    expect(result.current.reserve.data?.reserve.amountCents).toBe(2),
  );
});
