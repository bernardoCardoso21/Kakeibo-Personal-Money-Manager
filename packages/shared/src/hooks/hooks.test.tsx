import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import type { ReactNode } from 'react';
import { afterAll, afterEach, beforeAll, describe, expect, it } from 'vitest';
import { createApiClient } from '@kakeibo/api-client';
import {
  ApiError,
  ApiProvider,
  useAdjustSource,
  useBudget,
  useCategories,
  useCreateSource,
  useCreateTransaction,
  useDeleteSource,
  useSources,
  useTransactions,
} from '../index';

const base = 'http://api.test';
const server = setupServer();
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const eur = (amountCents: number) => ({
  amountCents,
  currency: 'EUR' as const,
});
const source = (id: string, name: string, cents: number) => ({
  id,
  name,
  kind: 'bank',
  openingBalance: eur(0),
  balance: eur(cents),
  color: '#000000',
  icon: 'landmark',
  createdAt: '2026-12-01T00:00:00Z',
  updatedAt: '2026-12-01T00:00:00Z',
});

function setup() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const client = createApiClient({ baseUrl: base });
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>
      <ApiProvider client={client}>{children}</ApiProvider>
    </QueryClientProvider>
  );
  return { wrapper, queryClient };
}

describe('useSources', () => {
  it('returns the items and sends includeArchived', async () => {
    let seen: string | null = null;
    server.use(
      http.get(`${base}/sources`, ({ request }) => {
        seen = new URL(request.url).searchParams.get('includeArchived');
        return HttpResponse.json({ items: [source('a', 'Bank 1', 100000)] });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(() => useSources({ includeArchived: true }), {
      wrapper,
    });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data?.[0]?.name).toBe('Bank 1');
    expect(seen).toBe('true');
  });

  it('surfaces a Problem Details error as ApiError', async () => {
    server.use(
      http.get(`${base}/sources`, () =>
        HttpResponse.json(
          {
            type: 'about:blank',
            title: 'Unauthorized',
            status: 401,
            detail: 'token expired',
          },
          {
            status: 401,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
      ),
    );
    const { wrapper } = setup();
    const { result } = renderHook(() => useSources(), { wrapper });
    await waitFor(() => expect(result.current.isError).toBe(true));
    expect(result.current.error).toBeInstanceOf(ApiError);
    expect((result.current.error as ApiError).status).toBe(401);
    expect((result.current.error as ApiError).detail).toBe('token expired');
  });
});

describe('source mutations', () => {
  it('creating a source refetches the list', async () => {
    let items = [source('a', 'Bank 1', 0)];
    server.use(
      http.get(`${base}/sources`, () => HttpResponse.json({ items })),
      http.post(`${base}/sources`, async ({ request }) => {
        const body = (await request.json()) as { name: string };
        items = [...items, source('b', body.name, 0)];
        return HttpResponse.json(items[1], { status: 201 });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(
      () => ({ list: useSources(), create: useCreateSource() }),
      {
        wrapper,
      },
    );
    await waitFor(() => expect(result.current.list.data).toHaveLength(1));
    await act(() =>
      result.current.create.mutateAsync({ name: 'Bank 2', kind: 'bank' }),
    );
    await waitFor(() => expect(result.current.list.data).toHaveLength(2));
  });

  it('adjusting a source sends the actual balance and refreshes balances', async () => {
    let balance = 100000;
    let sent: unknown;
    server.use(
      http.get(`${base}/sources`, () =>
        HttpResponse.json({ items: [source('a', 'Bank 1', balance)] }),
      ),
      http.post(`${base}/sources/a/adjust`, async ({ request }) => {
        sent = await request.json();
        balance = 95000;
        return HttpResponse.json({ source: source('a', 'Bank 1', balance) });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(
      () => ({ list: useSources(), adjust: useAdjustSource() }),
      {
        wrapper,
      },
    );
    await waitFor(() =>
      expect(result.current.list.data?.[0]?.balance.amountCents).toBe(100000),
    );
    await act(() =>
      result.current.adjust.mutateAsync({ id: 'a', actualBalance: eur(95000) }),
    );
    expect(sent).toMatchObject({ actualBalance: eur(95000) });
    await waitFor(() =>
      expect(result.current.list.data?.[0]?.balance.amountCents).toBe(95000),
    );
  });

  it('a 409 on delete rejects with an ApiError', async () => {
    server.use(
      http.delete(`${base}/sources/a`, () =>
        HttpResponse.json(
          {
            type: 'about:blank',
            title: 'Conflict',
            status: 409,
            detail: 'archive it instead',
          },
          {
            status: 409,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
      ),
    );
    const { wrapper } = setup();
    const { result } = renderHook(() => useDeleteSource(), { wrapper });
    await expect(
      act(() => result.current.mutateAsync('a')),
    ).rejects.toMatchObject({
      status: 409,
      detail: 'archive it instead',
    });
  });
});

describe('useCategories', () => {
  it('passes the kind filter', async () => {
    let kind: string | null = null;
    server.use(
      http.get(`${base}/categories`, ({ request }) => {
        kind = new URL(request.url).searchParams.get('kind');
        return HttpResponse.json({ items: [] });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(() => useCategories({ kind: 'income' }), {
      wrapper,
    });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(kind).toBe('income');
  });
});

describe('useTransactions', () => {
  const tx = (id: string) => ({
    id,
    type: 'expense',
    amount: eur(100),
    date: '2026-12-14',
    sourceId: 'a',
    categoryId: 'c',
    addsToBudget: false,
    createdAt: '2026-12-14T00:00:00Z',
    updatedAt: '2026-12-14T00:00:00Z',
  });

  it('pages with the cursor and stops when there is none', async () => {
    const cursors: Array<string | null> = [];
    server.use(
      http.get(`${base}/transactions`, ({ request }) => {
        const cursor = new URL(request.url).searchParams.get('cursor');
        cursors.push(cursor);
        return cursor
          ? HttpResponse.json({ items: [tx('t2')] })
          : HttpResponse.json({ items: [tx('t1')], nextCursor: 'next' });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(() => useTransactions({ q: 'box' }), {
      wrapper,
    });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.hasNextPage).toBe(true);
    await act(() => result.current.fetchNextPage());
    await waitFor(() => expect(result.current.data?.pages).toHaveLength(2));
    expect(result.current.hasNextPage).toBe(false);
    expect(cursors).toEqual([null, 'next']);
  });

  it('creating a transaction refreshes transactions and source balances', async () => {
    let sourcesCalls = 0;
    let txCalls = 0;
    server.use(
      http.get(`${base}/sources`, () => {
        sourcesCalls++;
        return HttpResponse.json({ items: [] });
      }),
      http.get(`${base}/transactions`, () => {
        txCalls++;
        return HttpResponse.json({ items: [] });
      }),
      http.post(`${base}/transactions`, () =>
        HttpResponse.json(tx('new'), { status: 201 }),
      ),
    );
    const { wrapper } = setup();
    const { result } = renderHook(
      () => ({
        s: useSources(),
        t: useTransactions({}),
        create: useCreateTransaction(),
      }),
      { wrapper },
    );
    await waitFor(() =>
      expect(result.current.t.isSuccess && result.current.s.isSuccess).toBe(
        true,
      ),
    );
    await act(() =>
      result.current.create.mutateAsync({
        type: 'expense',
        amount: eur(100),
        date: '2026-12-14',
        sourceId: 'a',
        categoryId: 'c',
      }),
    );
    await waitFor(() => {
      expect(sourcesCalls).toBe(2);
      expect(txCalls).toBe(2);
    });
  });
});

describe('useBudget', () => {
  it('reads the month budget', async () => {
    server.use(
      http.get(`${base}/budgets/2026-12`, () =>
        HttpResponse.json({
          month: '2026-12',
          base: eur(150000),
          baseSource: 'set',
          extra: eur(0),
          effective: eur(150000),
        }),
      ),
    );
    const { wrapper } = setup();
    const { result } = renderHook(() => useBudget('2026-12'), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data?.effective.amountCents).toBe(150000);
  });
});
