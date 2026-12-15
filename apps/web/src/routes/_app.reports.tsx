import { createFileRoute } from '@tanstack/react-router';
import { ReportsPage } from '@/features/reports/ReportsPage';

export const Route = createFileRoute('/_app/reports')({
  validateSearch: (
    search: Record<string, unknown>,
  ): { period?: string; key?: string } => ({
    period: typeof search.period === 'string' ? search.period : undefined,
    key: typeof search.key === 'string' ? search.key : undefined,
  }),
  component: ReportsPage,
});
