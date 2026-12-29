import type { Schemas } from '@kakeibo/api-client';
import { addMonths } from '@kakeibo/shared';
import { eur } from '@/test/utils';

export function stream(
  n: number,
  name: string,
  cents: number[],
  over: Partial<Schemas['IncomeStream']> = {},
): Schemas['IncomeStream'] {
  return {
    categoryId: `00000000-0000-4000-8000-${String(n).padStart(12, '0')}`,
    name,
    color: '#111111',
    icon: 'store',
    total: eur(cents.reduce((a, b) => a + b, 0)),
    byMonth: cents.map(eur),
    ...over,
  };
}

export function trend(
  end: string,
  streams: Schemas['IncomeStream'][],
  count = 12,
): Schemas['IncomeTrend'] {
  const months = Array.from({ length: count }, (_, i) =>
    addMonths(end, i - count + 1),
  );
  return { start: months[0] ?? end, end, months, streams };
}
