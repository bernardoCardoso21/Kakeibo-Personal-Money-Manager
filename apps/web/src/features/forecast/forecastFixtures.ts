import type { Schemas } from '@kakeibo/api-client';
import { bank1, eur, food, salary } from '@/test/utils';

export const RULE = '99999999-9999-4999-8999-999999999999';

export const forecast: Schemas['Forecast'] = {
  today: '2026-12-14',
  openingBalance: eur(500000),
  averagedMonths: 3,
  averageIncome: eur(20000),
  averageExpense: eur(70000),
  months: [
    {
      month: '2026-12',
      committedIncome: eur(0),
      committedExpense: eur(4500),
      projectedIncome: eur(11100),
      projectedExpense: eur(22200),
      balance: eur(484400),
      committedBalance: eur(495500),
      items: [
        {
          date: '2026-12-20',
          type: 'expense',
          amount: eur(4500),
          sourceId: bank1.id,
          categoryId: food.id,
          note: 'Christmas dinner',
        },
      ],
    },
    {
      month: '2027-01',
      committedIncome: eur(185000),
      committedExpense: eur(0),
      projectedIncome: eur(20000),
      projectedExpense: eur(70000),
      balance: eur(619400),
      committedBalance: eur(680500),
      items: [
        {
          date: '2027-01-25',
          type: 'income',
          amount: eur(185000),
          sourceId: bank1.id,
          categoryId: salary.id,
          ruleId: RULE,
        },
      ],
    },
    {
      month: '2027-02',
      committedIncome: eur(0),
      committedExpense: eur(0),
      projectedIncome: eur(20000),
      projectedExpense: eur(70000),
      balance: eur(569400),
      committedBalance: eur(680500),
      items: [],
    },
  ],
};

export const withoutProjection: Schemas['Forecast'] = {
  today: forecast.today,
  openingBalance: forecast.openingBalance,
  averagedMonths: 0,
  months: forecast.months.map((m) => ({
    ...m,
    projectedIncome: eur(0),
    projectedExpense: eur(0),
    balance: m.committedBalance,
  })),
};
