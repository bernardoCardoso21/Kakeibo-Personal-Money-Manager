import { createFileRoute } from '@tanstack/react-router';
import { ForecastPage } from '@/features/forecast/ForecastPage';
import {
  normalizeMonths,
  type MonthChoice,
} from '@/features/forecast/forecastSearch';

export const Route = createFileRoute('/_app/forecast')({
  validateSearch: (
    search: Record<string, unknown>,
  ): { months?: MonthChoice } => ({
    months:
      search.months === undefined ? undefined : normalizeMonths(search.months),
  }),
  component: ForecastPage,
});
