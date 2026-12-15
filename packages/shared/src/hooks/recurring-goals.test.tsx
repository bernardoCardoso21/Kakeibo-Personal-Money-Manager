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
  useCreateContribution,
  useCreateGoal,
  useCreateRecurringRule,
  useDashboard,
  useDeleteContribution,
  useDeleteGoal,
  useDeleteRecurringRule,
  useGoal,
  useGoals,
  usePauseRecurringRule,
  useRecurringRules,
  useResumeRecurringRule,
  useUpcomingRecurring,
  useUpdateGoal,
  useUpdateRecurringRule,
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
const ruleJson = (id: string, paused = false) => ({
  id,
  type: 'expense',
  amount: eur(1399),
  sourceId: 's1',
  categoryId: 'c1',
  frequency: 'monthly',
  interval: 1,
  startDate: '2026-12-15',
  nextRunDate: '2027-01-15',
  paused,
  createdAt: ts,
  updatedAt: ts,
});
const goalJson = (id: string, savedCents = 0) => ({
  id,
  name: 'Japan move',
  target: eur(500000),
  saved: eur(savedCents),
  remaining: eur(500000 - savedCents),
  percent: savedCents / 5000,
  color: '#0ea5e9',
  icon: 'plane',
  createdAt: ts,
  updatedAt: ts,
});
const dashboardJson = (freeCents: number) => ({
  today: '2026-12-15',
  incomeBar: {
    month: '2026-12',
    received: eur(150000),
    expected: eur(50000),
    capacity: eur(200000),
    spent: eur(40000),
    remaining: eur(160000),
    percent: 20,
    status: 'ok',
  },
  safeToSpendToday: eur(2500),
  netWorth: eur(1000000),
  allocatedToGoals: eur(1000000 - freeCents),
  freeMoney: eur(freeCents),
  monthBudget: {
    effective: eur(100000),
    spent: eur(40000),
    remaining: eur(60000),
    percent: 40,
    status: 'ok',
  },
  upcomingRecurring: [],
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

function counter() {
  const counts = { dashboard: 0 };
  server.use(
    http.get(`${base}/dashboard`, () => {
      counts.dashboard++;
      return HttpResponse.json(dashboardJson(500000));
    }),
  );
  return counts;
}

describe('useDashboard', () => {
  it('returns the dashboard', async () => {
    server.use(
      http.get(`${base}/dashboard`, () =>
        HttpResponse.json(dashboardJson(400000)),
      ),
    );
    const { wrapper } = setup();
    const { result } = renderHook(() => useDashboard(), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data?.incomeBar.capacity.amountCents).toBe(200000);
    expect(result.current.data?.freeMoney.amountCents).toBe(400000);
  });
});

describe('recurring hooks', () => {
  it('lists rules and upcoming occurrences with the days parameter', async () => {
    let days: string | null = null;
    server.use(
      http.get(`${base}/recurring`, () =>
        HttpResponse.json({ items: [ruleJson('r1')] }),
      ),
      http.get(`${base}/recurring/upcoming`, ({ request }) => {
        days = new URL(request.url).searchParams.get('days');
        return HttpResponse.json({
          items: [
            {
              ruleId: 'r1',
              date: '2026-12-20',
              type: 'expense',
              amount: eur(1399),
              sourceId: 's1',
              categoryId: 'c1',
            },
          ],
        });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(
      () => ({
        rules: useRecurringRules(),
        upcoming: useUpcomingRecurring(30),
      }),
      { wrapper },
    );
    await waitFor(() => expect(result.current.upcoming.isSuccess).toBe(true));
    await waitFor(() => expect(result.current.rules.isSuccess).toBe(true));
    expect(result.current.rules.data?.[0]?.id).toBe('r1');
    expect(result.current.upcoming.data?.[0]?.date).toBe('2026-12-20');
    expect(days).toBe('30');
  });

  it('creating a rule refetches the rules and the dashboard', async () => {
    let items = [ruleJson('r1')];
    let sent: unknown;
    const counts = counter();
    server.use(
      http.get(`${base}/recurring`, () => HttpResponse.json({ items })),
      http.post(`${base}/recurring`, async ({ request }) => {
        sent = await request.json();
        items = [...items, ruleJson('r2')];
        return HttpResponse.json(items[1], { status: 201 });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(
      () => ({
        list: useRecurringRules(),
        dash: useDashboard(),
        create: useCreateRecurringRule(),
      }),
      { wrapper },
    );
    await waitFor(() => expect(result.current.list.data).toHaveLength(1));
    await waitFor(() => expect(counts.dashboard).toBe(1));
    const body = {
      type: 'expense' as const,
      amount: eur(1399),
      sourceId: 's1',
      categoryId: 'c1',
      frequency: 'monthly' as const,
      interval: 1,
      startDate: '2026-12-15',
    };
    await act(() => result.current.create.mutateAsync(body));
    await waitFor(() => expect(result.current.list.data).toHaveLength(2));
    await waitFor(() => expect(counts.dashboard).toBe(2));
    expect(sent).toEqual(body);
  });

  it('updates, pauses, resumes and deletes by id', async () => {
    const calls: string[] = [];
    let patch: unknown;
    server.use(
      http.get(`${base}/recurring`, () =>
        HttpResponse.json({ items: [ruleJson('r1')] }),
      ),
      http.patch(`${base}/recurring/:id`, async ({ params, request }) => {
        calls.push(`patch ${String(params.id)}`);
        patch = await request.json();
        return HttpResponse.json(ruleJson('r1'));
      }),
      http.post(`${base}/recurring/:id/pause`, ({ params }) => {
        calls.push(`pause ${String(params.id)}`);
        return HttpResponse.json(ruleJson('r1', true));
      }),
      http.post(`${base}/recurring/:id/resume`, ({ params }) => {
        calls.push(`resume ${String(params.id)}`);
        return HttpResponse.json(ruleJson('r1'));
      }),
      http.delete(`${base}/recurring/:id`, ({ params }) => {
        calls.push(`delete ${String(params.id)}`);
        return new HttpResponse(null, { status: 204 });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(
      () => ({
        update: useUpdateRecurringRule(),
        pause: usePauseRecurringRule(),
        resume: useResumeRecurringRule(),
        remove: useDeleteRecurringRule(),
      }),
      { wrapper },
    );
    await act(() =>
      result.current.update.mutateAsync({ id: 'r1', endDate: null }),
    );
    const paused = await act(() => result.current.pause.mutateAsync('r1'));
    expect(paused.paused).toBe(true);
    await act(() => result.current.resume.mutateAsync('r1'));
    await act(() => result.current.remove.mutateAsync('r1'));
    expect(calls).toEqual(['patch r1', 'pause r1', 'resume r1', 'delete r1']);
    expect(patch).toEqual({ endDate: null });
  });

  it('surfaces a 409 as ApiError', async () => {
    server.use(
      http.post(`${base}/recurring/:id/resume`, () =>
        HttpResponse.json(
          { type: 'about:blank', title: 'Conflict', status: 409 },
          { status: 409 },
        ),
      ),
    );
    const { wrapper } = setup();
    const { result } = renderHook(() => useResumeRecurringRule(), { wrapper });
    await expect(
      act(() => result.current.mutateAsync('r1')),
    ).rejects.toBeInstanceOf(ApiError);
  });
});

describe('goal hooks', () => {
  it('lists goals with includeArchived and gets one with its contributions', async () => {
    let seen: string | null = null;
    server.use(
      http.get(`${base}/goals`, ({ request }) => {
        seen = new URL(request.url).searchParams.get('includeArchived');
        return HttpResponse.json({ items: [goalJson('g1', 1000)] });
      }),
      http.get(`${base}/goals/:id`, ({ params }) =>
        HttpResponse.json({
          ...goalJson(String(params.id), 1000),
          contributions: [
            {
              id: 'k1',
              goalId: String(params.id),
              amount: eur(1000),
              date: '2026-12-15',
              createdAt: ts,
            },
          ],
        }),
      ),
    );
    const { wrapper } = setup();
    const { result } = renderHook(
      () => ({
        list: useGoals({ includeArchived: true }),
        one: useGoal('g1'),
        none: useGoal(undefined),
      }),
      { wrapper },
    );
    await waitFor(() => expect(result.current.list.isSuccess).toBe(true));
    await waitFor(() => expect(result.current.one.isSuccess).toBe(true));
    expect(seen).toBe('true');
    expect(result.current.list.data?.[0]?.saved.amountCents).toBe(1000);
    expect(result.current.one.data?.contributions).toHaveLength(1);
    expect(result.current.none.fetchStatus).toBe('idle');
  });

  it('a contribution refetches the goals and the dashboard', async () => {
    let saved = 0;
    let sent: unknown;
    const counts = counter();
    server.use(
      http.get(`${base}/goals`, () =>
        HttpResponse.json({ items: [goalJson('g1', saved)] }),
      ),
      http.post(`${base}/goals/:id/contributions`, async ({ request }) => {
        sent = await request.json();
        saved += 5000;
        return HttpResponse.json(
          {
            id: 'k1',
            goalId: 'g1',
            amount: eur(5000),
            date: '2026-12-15',
            createdAt: ts,
          },
          { status: 201 },
        );
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(
      () => ({
        list: useGoals(),
        dash: useDashboard(),
        contribute: useCreateContribution(),
      }),
      { wrapper },
    );
    await waitFor(() =>
      expect(result.current.list.data?.[0]?.saved.amountCents).toBe(0),
    );
    await waitFor(() => expect(counts.dashboard).toBe(1));
    await act(() =>
      result.current.contribute.mutateAsync({
        goalId: 'g1',
        amount: eur(5000),
        date: '2026-12-15',
      }),
    );
    await waitFor(() =>
      expect(result.current.list.data?.[0]?.saved.amountCents).toBe(5000),
    );
    await waitFor(() => expect(counts.dashboard).toBe(2));
    expect(sent).toEqual({ amount: eur(5000), date: '2026-12-15' });
  });

  it('creates, updates and deletes goals and contributions by id', async () => {
    const calls: string[] = [];
    server.use(
      http.get(`${base}/goals`, () => HttpResponse.json({ items: [] })),
      http.post(`${base}/goals`, async ({ request }) => {
        const body = (await request.json()) as { name: string };
        calls.push(`create ${body.name}`);
        return HttpResponse.json(goalJson('g1'), { status: 201 });
      }),
      http.patch(`${base}/goals/:id`, async ({ params, request }) => {
        const body = (await request.json()) as { archived?: boolean };
        calls.push(`patch ${String(params.id)} ${String(body.archived)}`);
        return HttpResponse.json(goalJson('g1'));
      }),
      http.delete(`${base}/goals/:id/contributions/:cid`, ({ params }) => {
        calls.push(`delete ${String(params.id)}/${String(params.cid)}`);
        return new HttpResponse(null, { status: 204 });
      }),
      http.delete(`${base}/goals/:id`, ({ params }) => {
        calls.push(`delete ${String(params.id)}`);
        return new HttpResponse(null, { status: 204 });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(
      () => ({
        create: useCreateGoal(),
        update: useUpdateGoal(),
        remove: useDeleteGoal(),
        removeContribution: useDeleteContribution(),
      }),
      { wrapper },
    );
    await act(() =>
      result.current.create.mutateAsync({ name: 'Car', target: eur(100) }),
    );
    await act(() =>
      result.current.update.mutateAsync({ id: 'g1', archived: true }),
    );
    await act(() =>
      result.current.removeContribution.mutateAsync({
        goalId: 'g1',
        contributionId: 'k1',
      }),
    );
    await act(() => result.current.remove.mutateAsync('g1'));
    expect(calls).toEqual([
      'create Car',
      'patch g1 true',
      'delete g1/k1',
      'delete g1',
    ]);
  });
});
