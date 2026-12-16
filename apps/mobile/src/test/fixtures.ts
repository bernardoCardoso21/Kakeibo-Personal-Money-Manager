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

export function category(
  id: string,
  name: string,
  sortOrder: number,
  extra: Partial<Schemas['Category']> = {},
): Schemas['Category'] {
  return {
    id,
    name,
    kind: 'expense',
    color: '#16a34a',
    icon: 'tag',
    isSystem: false,
    sortOrder,
    ...extra,
  };
}

export function source(
  id: string,
  name: string,
  extra: Partial<Schemas['Source']> = {},
): Schemas['Source'] {
  return {
    id,
    name,
    kind: 'bank',
    openingBalance: eur(0),
    balance: eur(0),
    color: '#000000',
    icon: 'landmark',
    createdAt: '2026-12-01T00:00:00Z',
    updatedAt: '2026-12-01T00:00:00Z',
    ...extra,
  };
}

export function transaction(
  id: string,
  extra: Partial<Schemas['Transaction']> = {},
): Schemas['Transaction'] {
  return {
    id,
    type: 'expense',
    amount: eur(1000),
    date: '2026-12-15',
    sourceId: 's1',
    categoryId: 'food',
    addsToBudget: false,
    createdAt: '2026-12-15T10:00:00Z',
    updatedAt: '2026-12-15T10:00:00Z',
    ...extra,
  };
}

export function summary(
  kind: 'day' | 'week' | 'month',
  key: string,
  extra: Partial<Schemas['PeriodSummary']> = {},
): Schemas['PeriodSummary'] {
  return {
    period: { kind, key, start: '2026-12-01', end: '2026-12-31' },
    income: eur(200000),
    expense: eur(50000),
    net: eur(150000),
    budget: eur(150000),
    spent: eur(50000),
    remaining: eur(100000),
    percent: 33.3,
    status: 'ok',
    byCategory: [
      {
        categoryId: 'food',
        name: 'Food',
        color: '#16a34a',
        icon: 'tag',
        amount: eur(30000),
        percent: 60,
      },
      {
        categoryId: 'tcg',
        name: 'TCGs',
        color: '#2563eb',
        icon: 'tag',
        amount: eur(20000),
        percent: 40,
      },
    ],
    byDay: [],
    ...extra,
  } as Schemas['PeriodSummary'];
}

export function goal(
  id: string,
  name: string,
  extra: Partial<Schemas['Goal']> = {},
): Schemas['Goal'] {
  return {
    id,
    name,
    target: eur(100000),
    saved: eur(25000),
    remaining: eur(75000),
    percent: 25,
    color: '#0ea5e9',
    icon: 'target',
    createdAt: '2026-12-01T00:00:00Z',
    updatedAt: '2026-12-01T00:00:00Z',
    ...extra,
  };
}

export function recurringRule(
  id: string,
  extra: Partial<Schemas['RecurringRule']> = {},
): Schemas['RecurringRule'] {
  return {
    id,
    type: 'expense',
    amount: eur(1299),
    sourceId: 's1',
    categoryId: 'subs',
    note: 'Netflix',
    frequency: 'monthly',
    interval: 1,
    dayOfMonth: 5,
    startDate: '2026-01-05',
    nextRunDate: '2027-01-05',
    paused: false,
    createdAt: '2026-01-01T00:00:00Z',
    updatedAt: '2026-01-01T00:00:00Z',
    ...extra,
  };
}
