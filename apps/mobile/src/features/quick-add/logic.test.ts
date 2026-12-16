import type { Schemas } from '@kakeibo/api-client';
import { dashboard } from '@/test/fixtures';
import {
  amountCents,
  applyExpenseToDashboard,
  buildExpense,
  defaultSourceId,
  keypadReducer,
  rankCategories,
  recentWindow,
  type KeypadKey,
} from './logic';

type Category = Schemas['Category'];
type Source = Schemas['Source'];
type Transaction = Schemas['Transaction'];

const press = (keys: KeypadKey[], start = '') =>
  keys.reduce(keypadReducer, start);

describe('keypadReducer', () => {
  it.each<[KeypadKey[], string]>([
    [['1', '2'], '12'],
    [['0', '0', '5'], '5'],
    [[','], '0,'],
    [['1', ',', '5', '0'], '1,50'],
    [['1', ',', '5', '0', '9'], '1,50'],
    [['1', ',', ','], '1,'],
    [['1', '2', 'back'], '1'],
    [['back'], ''],
    [['1', ',', '5', 'clear'], ''],
    [['1', '2', '3', '4', '5', '6', '7', '8', '9', '0'], '123456789'],
    [
      ['1', '2', '3', '4', '5', '6', '7', '8', '9', ',', '9', '9'],
      '123456789,99',
    ],
  ])('%j gives %j', (keys, expected) => {
    expect(press(keys)).toBe(expected);
  });
});

describe('amountCents', () => {
  it.each<[string, number | null]>([
    ['', null],
    ['0', null],
    ['0,', null],
    ['0,00', null],
    ['12', 1200],
    ['12,', 1200],
    ['12,5', 1250],
    ['0,07', 7],
    ['123456789,99', 12345678999],
  ])('%j is %j cents', (text, expected) => {
    expect(amountCents(text)).toBe(expected);
  });
});

const category = (
  id: string,
  sortOrder: number,
  extra: Partial<Category> = {},
): Category => ({
  id,
  name: id,
  kind: 'expense',
  color: '#000000',
  icon: 'tag',
  isSystem: false,
  sortOrder,
  ...extra,
});

const tx = (
  id: string,
  extra: Partial<Transaction> & { categoryId?: string; sourceId?: string },
): Transaction => ({
  id,
  type: 'expense',
  amount: { amountCents: 100, currency: 'EUR' },
  date: '2026-12-10',
  sourceId: 's1',
  addsToBudget: false,
  createdAt: '2026-12-10T10:00:00Z',
  updatedAt: '2026-12-10T10:00:00Z',
  ...extra,
});

describe('rankCategories', () => {
  it('puts the most used expense categories first, then by sort order and name', () => {
    const categories = [
      category('food', 1),
      category('bills', 2),
      category('fun', 3),
      category('beta', 3, { name: 'Beta' }),
      category('alpha', 3, { name: 'Alpha' }),
    ];
    const recent = [
      tx('a', { categoryId: 'fun' }),
      tx('b', { categoryId: 'fun' }),
      tx('c', { categoryId: 'bills' }),
    ];
    expect(rankCategories(categories, recent).map((c) => c.id)).toEqual([
      'fun',
      'bills',
      'food',
      'alpha',
      'beta',
    ]);
  });

  it('drops archived and income categories and ignores non-expense transactions', () => {
    const categories = [
      category('food', 1),
      category('old', 2, { archivedAt: '2026-11-01T00:00:00Z' }),
      category('salary', 0, { kind: 'income' }),
      category('bills', 3),
    ];
    const recent = [
      tx('a', { type: 'income', categoryId: 'bills' }),
      tx('b', { categoryId: 'old' }),
    ];
    expect(rankCategories(categories, recent).map((c) => c.id)).toEqual([
      'food',
      'bills',
    ]);
  });
});

const source = (id: string, extra: Partial<Source> = {}): Source => ({
  id,
  name: id,
  kind: 'bank',
  openingBalance: { amountCents: 0, currency: 'EUR' },
  balance: { amountCents: 0, currency: 'EUR' },
  color: '#000000',
  icon: 'landmark',
  createdAt: '2026-12-01T00:00:00Z',
  updatedAt: '2026-12-01T00:00:00Z',
  ...extra,
});

describe('defaultSourceId', () => {
  const sources = [source('s1'), source('s2'), source('s3')];

  it('uses the source of the newest expense by date, then by creation time', () => {
    const recent = [
      tx('a', { sourceId: 's1', date: '2026-12-09' }),
      tx('b', {
        sourceId: 's3',
        date: '2026-12-10',
        createdAt: '2026-12-10T09:00:00Z',
      }),
      tx('c', {
        sourceId: 's2',
        date: '2026-12-10',
        createdAt: '2026-12-10T11:00:00Z',
      }),
    ];
    expect(defaultSourceId(sources, recent)).toBe('s2');
  });

  it('skips transfers and expenses from archived sources', () => {
    const withArchived = [
      source('s1'),
      source('s2', { archivedAt: '2026-12-11T00:00:00Z' }),
    ];
    const recent = [
      tx('a', { sourceId: 's1', date: '2026-12-01' }),
      tx('b', { sourceId: 's2', date: '2026-12-09' }),
      tx('c', { type: 'transfer', sourceId: 's2', date: '2026-12-10' }),
    ];
    expect(defaultSourceId(withArchived, recent)).toBe('s1');
  });

  it('falls back to the first active source, or null when there is none', () => {
    expect(
      defaultSourceId(
        [source('s1', { archivedAt: '2026-12-01T00:00:00Z' }), source('s2')],
        [],
      ),
    ).toBe('s2');
    expect(defaultSourceId([], [])).toBeNull();
  });
});

describe('buildExpense', () => {
  const base = {
    amountText: '12,5',
    categoryId: 'food',
    sourceId: 's1',
    date: '2026-12-16',
    note: '',
  };

  it('builds an EUR expense in cents without an empty note', () => {
    expect(buildExpense(base)).toEqual({
      type: 'expense',
      amount: { amountCents: 1250, currency: 'EUR' },
      categoryId: 'food',
      sourceId: 's1',
      date: '2026-12-16',
    });
  });

  it('keeps a trimmed note', () => {
    expect(buildExpense({ ...base, note: '  lunch ' })?.note).toBe('lunch');
  });

  it.each([
    { amountText: '0' },
    { amountText: '' },
    { categoryId: null },
    { sourceId: null },
  ])('is null when a required value is missing: %j', (missing) => {
    expect(buildExpense({ ...base, ...missing })).toBeNull();
  });
});

describe('recentWindow', () => {
  it('covers the last 90 days including today', () => {
    expect(recentWindow('2026-12-16')).toEqual({
      from: '2026-09-18',
      to: '2026-12-16',
    });
  });
});

describe('applyExpenseToDashboard', () => {
  const base = dashboard();

  it('adds a this-month expense to spent and takes it from what is left', () => {
    const next = applyExpenseToDashboard(base, 1000, '2026-12-10');
    expect(next.incomeBar.spent.amountCents).toBe(51000);
    expect(next.incomeBar.remaining.amountCents).toBe(149000);
    expect(next.monthBudget.spent.amountCents).toBe(51000);
    expect(next.monthBudget.remaining.amountCents).toBe(99000);
  });

  it('lowers safe-to-spend only for an expense dated today, never below zero', () => {
    expect(
      applyExpenseToDashboard(base, 1000, '2026-12-16').safeToSpendToday
        .amountCents,
    ).toBe(3250);
    expect(
      applyExpenseToDashboard(base, 9999, '2026-12-16').safeToSpendToday
        .amountCents,
    ).toBe(0);
    expect(
      applyExpenseToDashboard(base, 1000, '2026-12-10').safeToSpendToday
        .amountCents,
    ).toBe(4250);
  });

  it('leaves the dashboard alone for another month', () => {
    expect(applyExpenseToDashboard(base, 1000, '2026-11-30')).toEqual(base);
  });
});
