import type { Schemas } from '@kakeibo/api-client';

export const eur = (amountCents: number) => ({
  amountCents,
  currency: 'EUR' as const,
});

export function dashboard(
  overrides: Partial<Schemas['Dashboard']> = {},
): Schemas['Dashboard'] {
  return {
    today: '2026-12-16',
    incomeBar: {
      month: '2026-12',
      received: eur(200000),
      expected: eur(0),
      capacity: eur(200000),
      spent: eur(50000),
      remaining: eur(150000),
      percent: 25,
      status: 'ok',
    },
    safeToSpendToday: eur(4250),
    netWorth: eur(1234500),
    allocatedToGoals: eur(0),
    freeMoney: eur(1234500),
    monthBudget: {
      effective: eur(150000),
      spent: eur(50000),
      remaining: eur(100000),
      percent: 33.3,
      status: 'ok',
    },
    upcomingRecurring: [],
    ...overrides,
  };
}
