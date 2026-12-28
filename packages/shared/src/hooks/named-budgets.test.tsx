import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import type { ReactNode } from 'react';
import { afterAll, afterEach, beforeAll, describe, expect, it } from 'vitest';
import { createApiClient } from '@kakeibo/api-client';
import {
  ApiProvider,
  useCreateNamedBudget,
  useDeleteNamedBudget,
  useDeleteTransaction,
  useNamedBudget,
  useNamedBudgets,
  useUpdateNamedBudget,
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
const ts = '2026-12-01T00:00:00Z';
const budgetJson = (id: string, spentCents = 0, from = '2026-12-01') => ({
  id,
  name: 'Groceries',
  amount: eur(20000),
  categoryIds: ['c1'],
  period: 'month',
  from,
  to: '2026-12-31',
  spent: eur(spentCents),
  remaining: eur(20000 - spentCents),
  percent: spentCents / 200,
  status: 'ok',
  archived: false,
  createdAt: ts,
  updatedAt: ts,
});

function setup({ retry = false }: { retry?: number | false } = {}) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry }, mutations: { retry: false } },
  });
  const client = createApiClient({ baseUrl: base });
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>
      <ApiProvider client={client}>{children}</ApiProvider>
    </QueryClientProvider>
  );
  return { wrapper };
}

describe('named budget hooks', () => {
  it('lists budgets with includeArchived', async () => {
    let seen: string | null = null;
    server.use(
      http.get(`${base}/named-budgets`, ({ request }) => {
        seen = new URL(request.url).searchParams.get('includeArchived');
        return HttpResponse.json({ items: [budgetJson('b1', 500)] });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(
      () => useNamedBudgets({ includeArchived: true }),
      { wrapper },
    );
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(seen).toBe('true');
    expect(result.current.data?.[0]?.spent.amountCents).toBe(500);
  });

  it('gets one budget for a date and keeps it while the next period loads', async () => {
    const dates: (string | null)[] = [];
    let release = () => {};
    const held = new Promise<void>((resolve) => {
      release = resolve;
    });
    server.use(
      http.get(`${base}/named-budgets/:id`, async ({ params, request }) => {
        const date = new URL(request.url).searchParams.get('date');
        dates.push(date);
        if (date === '2026-11-30') await held;
        return HttpResponse.json(
          budgetJson(String(params.id), 0, `${date?.slice(0, 7)}-01`),
        );
      }),
    );
    const { wrapper } = setup();
    const { result, rerender } = renderHook(
      ({ date }: { date: string | undefined }) => useNamedBudget('b1', date),
      { wrapper, initialProps: { date: undefined as string | undefined } },
    );
    expect(result.current.fetchStatus).toBe('idle');

    rerender({ date: '2026-12-15' });
    await waitFor(() => expect(result.current.data?.from).toBe('2026-12-01'));

    rerender({ date: '2026-11-30' });
    await waitFor(() => expect(dates).toEqual(['2026-12-15', '2026-11-30']));
    expect(result.current.data?.from).toBe('2026-12-01');

    release();
    await waitFor(() => expect(result.current.data?.from).toBe('2026-11-01'));
  });

  it('deleting a transaction refetches the budgets', async () => {
    let spent = 500;
    server.use(
      http.get(`${base}/named-budgets`, () =>
        HttpResponse.json({ items: [budgetJson('b1', spent)] }),
      ),
      http.delete(`${base}/transactions/:id`, () => {
        spent = 0;
        return new HttpResponse(null, { status: 204 });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(
      () => ({ list: useNamedBudgets(), remove: useDeleteTransaction() }),
      { wrapper },
    );
    await waitFor(() =>
      expect(result.current.list.data?.[0]?.spent.amountCents).toBe(500),
    );
    await act(() => result.current.remove.mutateAsync('t1'));
    await waitFor(() =>
      expect(result.current.list.data?.[0]?.spent.amountCents).toBe(0),
    );
  });

  it('creates, updates and deletes by id, refetching the budgets each time', async () => {
    const calls: string[] = [];
    let lists = 0;
    server.use(
      http.get(`${base}/named-budgets`, () => {
        lists++;
        return HttpResponse.json({ items: [] });
      }),
      http.post(`${base}/named-budgets`, async ({ request }) => {
        const body = (await request.json()) as { name: string };
        calls.push(`create ${body.name}`);
        return HttpResponse.json(budgetJson('b1'), { status: 201 });
      }),
      http.patch(`${base}/named-budgets/:id`, async ({ params, request }) => {
        const body = (await request.json()) as { archived?: boolean };
        calls.push(`patch ${String(params.id)} ${String(body.archived)}`);
        return HttpResponse.json(budgetJson('b1'));
      }),
      http.delete(`${base}/named-budgets/:id`, ({ params }) => {
        calls.push(`delete ${String(params.id)}`);
        return new HttpResponse(null, { status: 204 });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(
      () => ({
        list: useNamedBudgets(),
        create: useCreateNamedBudget(),
        update: useUpdateNamedBudget(),
        remove: useDeleteNamedBudget(),
      }),
      { wrapper },
    );
    await waitFor(() => expect(lists).toBe(1));
    await act(() =>
      result.current.create.mutateAsync({
        name: 'Fun',
        amount: eur(100),
        categoryIds: ['c1'],
        period: 'month',
      }),
    );
    await waitFor(() => expect(lists).toBe(2));
    await act(() =>
      result.current.update.mutateAsync({ id: 'b1', archived: true }),
    );
    await waitFor(() => expect(lists).toBe(3));
    await act(() => result.current.remove.mutateAsync('b1'));
    await waitFor(() => expect(lists).toBe(4));
    expect(calls).toEqual(['create Fun', 'patch b1 true', 'delete b1']);
  });

  it('deleting a budget drops its own periods without asking for them again', async () => {
    let deleted = false;
    let reads = 0;
    server.use(
      http.get(`${base}/named-budgets`, () =>
        HttpResponse.json({ items: deleted ? [] : [budgetJson('b1')] }),
      ),
      http.get(`${base}/named-budgets/:id`, () => {
        reads++;
        return deleted
          ? HttpResponse.json(
              { type: 'about:blank', title: 'Not Found', status: 404 },
              {
                status: 404,
                headers: { 'Content-Type': 'application/problem+json' },
              },
            )
          : HttpResponse.json(budgetJson('b1'));
      }),
      http.delete(`${base}/named-budgets/:id`, () => {
        deleted = true;
        return new HttpResponse(null, { status: 204 });
      }),
    );
    const { wrapper } = setup({ retry: 1 });
    const { result } = renderHook(
      () => {
        const list = useNamedBudgets();
        const paged = list.data?.length ? '2026-12-15' : undefined;
        return {
          list,
          one: useNamedBudget('b1', paged),
          remove: useDeleteNamedBudget(),
        };
      },
      { wrapper },
    );
    await waitFor(() => expect(result.current.one.isSuccess).toBe(true));
    await act(() => result.current.remove.mutateAsync('b1'));
    await waitFor(() => expect(result.current.list.data).toEqual([]));
    expect(reads).toBe(1);
  });
});
