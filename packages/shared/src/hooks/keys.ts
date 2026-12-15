import type { QueryClient } from '@tanstack/react-query';

export const keys = {
  sources: ['sources'] as const,
  categories: ['categories'] as const,
  transactions: ['transactions'] as const,
  budgets: ['budgets'] as const,
  summary: ['summary'] as const,
  dashboard: ['dashboard'] as const,
  recurring: ['recurring'] as const,
  goals: ['goals'] as const,
};

export function invalidateMoney(qc: QueryClient) {
  return Promise.all(
    [
      keys.sources,
      keys.transactions,
      keys.budgets,
      keys.summary,
      keys.dashboard,
    ].map((queryKey) => qc.invalidateQueries({ queryKey })),
  );
}
