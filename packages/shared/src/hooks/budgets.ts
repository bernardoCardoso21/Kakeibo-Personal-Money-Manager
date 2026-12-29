import type { Schemas } from '@kakeibo/api-client';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { unwrap, useApi } from './api';
import { invalidateMoney, keys } from './keys';

export function useBudget(month: string) {
  const api = useApi();
  return useQuery({
    queryKey: [...keys.budgets, month],
    queryFn: () =>
      unwrap(api.GET('/budgets/{month}', { params: { path: { month } } })),
  });
}

export function usePutBudget() {
  const api = useApi();
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({
      month,
      ...body
    }: { month: string } & Schemas['BudgetPut']) =>
      unwrap(
        api.PUT('/budgets/{month}', { params: { path: { month } }, body }),
      ),
    onSuccess: () => invalidateMoney(qc),
  });
}

export type SummaryRef =
  | { kind: 'day'; key: string }
  | { kind: 'week'; key: string }
  | { kind: 'month'; key: string };

export function useSummary(ref: SummaryRef) {
  const api = useApi();
  return useQuery({
    queryKey: [...keys.summary, ref.kind, ref.key],
    queryFn: () => {
      switch (ref.kind) {
        case 'day':
          return unwrap(
            api.GET('/summary/day/{date}', {
              params: { path: { date: ref.key } },
            }),
          );
        case 'week':
          return unwrap(
            api.GET('/summary/week/{week}', {
              params: { path: { week: ref.key } },
            }),
          );
        case 'month':
          return unwrap(
            api.GET('/summary/month/{month}', {
              params: { path: { month: ref.key } },
            }),
          );
      }
    },
  });
}

export function useIncomeTrend(end: string) {
  const api = useApi();
  return useQuery({
    queryKey: [...keys.summary, 'income-trend', end],
    queryFn: () =>
      unwrap(api.GET('/summary/income-trend', { params: { query: { end } } })),
  });
}
