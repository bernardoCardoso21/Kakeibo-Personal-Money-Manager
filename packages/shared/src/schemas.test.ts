import { describe, expect, it } from 'vitest';
import {
  adjustFormSchema,
  budgetFormSchema,
  categoryFormSchema,
  loginFormSchema,
  namedBudgetFormSchema,
  sourceFormSchema,
  transactionFormSchema,
  transferFormSchema,
} from './schemas';

const id = '3f2b8a52-2c61-4c0e-9a3e-0d9a3f3f2b8a';
const id2 = '4a2b8a52-2c61-4c0e-9a3e-0d9a3f3f2b8b';

describe('loginFormSchema', () => {
  it('accepts a valid login', () => {
    expect(
      loginFormSchema.safeParse({ email: 'a@b.pt', password: 'x' }).success,
    ).toBe(true);
  });

  it('rejects a bad email and an empty password', () => {
    const r = loginFormSchema.safeParse({ email: 'nope', password: '' });
    expect(r.success).toBe(false);
  });
});

describe('sourceFormSchema', () => {
  it('turns the opening balance text into cents', () => {
    const r = sourceFormSchema.parse({
      name: ' Bank 1 ',
      kind: 'bank',
      openingBalance: '1 000,00',
      color: '#0ea5e9',
    });
    expect(r.name).toBe('Bank 1');
    expect(r.openingBalanceCents).toBe(100000);
  });

  it('allows a negative opening balance', () => {
    const r = sourceFormSchema.parse({
      name: 'Card',
      kind: 'bank',
      openingBalance: '-50,00',
    });
    expect(r.openingBalanceCents).toBe(-5000);
  });

  it('defaults an empty opening balance to zero', () => {
    expect(
      sourceFormSchema.parse({ name: 'Cash', kind: 'cash', openingBalance: '' })
        .openingBalanceCents,
    ).toBe(0);
  });

  it.each([
    [{ name: '', kind: 'bank', openingBalance: '0' }],
    [{ name: 'X', kind: 'crypto', openingBalance: '0' }],
    [{ name: 'X', kind: 'bank', openingBalance: 'abc' }],
    [{ name: 'X', kind: 'bank', openingBalance: '0', color: 'blue' }],
  ])('rejects %j', (input) => {
    expect(sourceFormSchema.safeParse(input).success).toBe(false);
  });
});

describe('adjustFormSchema', () => {
  it('parses the actual balance, including a negative one', () => {
    expect(
      adjustFormSchema.parse({ actualBalance: '950,00' }).actualBalanceCents,
    ).toBe(95000);
    expect(
      adjustFormSchema.parse({ actualBalance: '-1,00' }).actualBalanceCents,
    ).toBe(-100);
  });

  it('requires a balance', () => {
    expect(adjustFormSchema.safeParse({ actualBalance: '' }).success).toBe(
      false,
    );
  });
});

describe('transactionFormSchema', () => {
  const base = {
    type: 'expense',
    amount: '12,50',
    date: '2026-12-14',
    sourceId: id,
    categoryId: id2,
  };

  it('parses an expense', () => {
    const r = transactionFormSchema.parse(base);
    expect(r.amountCents).toBe(1250);
    expect(r.type).toBe('expense');
  });

  it('requires a positive amount', () => {
    expect(
      transactionFormSchema.safeParse({ ...base, amount: '0' }).success,
    ).toBe(false);
    expect(
      transactionFormSchema.safeParse({ ...base, amount: '-3' }).success,
    ).toBe(false);
    expect(
      transactionFormSchema.safeParse({ ...base, amount: '' }).success,
    ).toBe(false);
  });

  it('requires a real calendar date', () => {
    expect(
      transactionFormSchema.safeParse({ ...base, date: '2026-02-30' }).success,
    ).toBe(false);
    expect(
      transactionFormSchema.safeParse({ ...base, date: '14/12/2026' }).success,
    ).toBe(false);
  });

  it('requires a source and a category', () => {
    expect(
      transactionFormSchema.safeParse({ ...base, sourceId: '' }).success,
    ).toBe(false);
    expect(
      transactionFormSchema.safeParse({ ...base, categoryId: '' }).success,
    ).toBe(false);
  });

  it('requires incomeKind for an income, and defaults addsToBudget for extra income', () => {
    const income = { ...base, type: 'income' };
    expect(transactionFormSchema.safeParse(income).success).toBe(false);
    const extra = transactionFormSchema.parse({
      ...income,
      incomeKind: 'extra',
    });
    expect(extra.addsToBudget).toBe(true);
    const regular = transactionFormSchema.parse({
      ...income,
      incomeKind: 'regular',
    });
    expect(regular.addsToBudget).toBe(false);
  });

  it('treats a null income kind (an unselected radio group) as missing', () => {
    const r = transactionFormSchema.safeParse({
      ...base,
      type: 'income',
      incomeKind: null,
    });
    expect(r.success).toBe(false);
    if (!r.success) {
      expect(r.error.issues.map((i) => i.message)).toEqual([
        'Choose regular or extra',
      ]);
    }
  });

  it('never lets a regular income add to the budget', () => {
    const r = transactionFormSchema.parse({
      ...base,
      type: 'income',
      incomeKind: 'regular',
      addsToBudget: true,
    });
    expect(r.addsToBudget).toBe(false);
  });

  it('drops incomeKind from an expense and trims an empty note', () => {
    const r = transactionFormSchema.parse({
      ...base,
      incomeKind: 'extra',
      note: '  ',
    });
    expect(r.incomeKind).toBeUndefined();
    expect(r.note).toBeUndefined();
  });
});

describe('transferFormSchema', () => {
  const base = {
    fromSourceId: id,
    toSourceId: id2,
    amount: '100',
    date: '2026-12-14',
  };

  it('parses a transfer', () => {
    expect(transferFormSchema.parse(base).amountCents).toBe(10000);
  });

  it('rejects the same source on both sides', () => {
    const r = transferFormSchema.safeParse({ ...base, toSourceId: id });
    expect(r.success).toBe(false);
    if (!r.success) expect(r.error.issues[0]?.path).toEqual(['toSourceId']);
  });
});

describe('categoryFormSchema', () => {
  it('accepts a name and kind', () => {
    expect(
      categoryFormSchema.parse({ name: ' Gym ', kind: 'expense' }).name,
    ).toBe('Gym');
  });

  it('rejects an empty name, a bad kind and a bad colour', () => {
    expect(
      categoryFormSchema.safeParse({ name: '', kind: 'expense' }).success,
    ).toBe(false);
    expect(categoryFormSchema.safeParse({ name: 'A', kind: 'x' }).success).toBe(
      false,
    );
    expect(
      categoryFormSchema.safeParse({ name: 'A', kind: 'expense', color: 'red' })
        .success,
    ).toBe(false);
  });
});

describe('categoryFormSchema tax fields', () => {
  const income = { name: 'Metafy', kind: 'income', taxed: true } as const;
  const from = '2026-01-01';

  it.each([
    ['25', 2500],
    ['11,5', 1150],
    ['11.25', 1125],
    ['0,01', 1],
    [' 100 % ', 10000],
  ])('reads the rate %s as %d basis points', (taxRate, rateBps) => {
    expect(
      categoryFormSchema.parse({ ...income, taxRate, taxFrom: from }).tax,
    ).toEqual({ rateBps, from });
  });

  it.each(['', '0', '-5', '100,01', '12,345', 'abc'])(
    'rejects the rate "%s"',
    (taxRate) => {
      const result = categoryFormSchema.safeParse({
        ...income,
        taxRate,
        taxFrom: from,
      });
      expect(result.error?.issues[0]?.path).toEqual(['taxRate']);
    },
  );

  it.each(['', '2026-02-30'])('rejects the date "%s"', (taxFrom) => {
    const result = categoryFormSchema.safeParse({
      ...income,
      taxRate: '25',
      taxFrom,
    });
    expect(result.error?.issues[0]?.path).toEqual(['taxFrom']);
  });

  it('marks tax payments on an expense category without a rate', () => {
    expect(
      categoryFormSchema.parse({
        name: 'IRS',
        kind: 'expense',
        taxed: true,
        taxRate: 'ignored',
        taxFrom: from,
      }).tax,
    ).toEqual({ from });
  });

  it('has no tax settings unless they are switched on', () => {
    expect(
      categoryFormSchema.parse({
        ...income,
        taxed: false,
        taxRate: 'x',
        taxFrom: '',
      }).tax,
    ).toBeUndefined();
    expect(
      categoryFormSchema.parse({ name: 'Gym', kind: 'expense' }).tax,
    ).toBeUndefined();
  });
});

describe('budgetFormSchema', () => {
  it('accepts zero and positive amounts', () => {
    expect(budgetFormSchema.parse({ amount: '1500' }).amountCents).toBe(150000);
    expect(budgetFormSchema.parse({ amount: '0' }).amountCents).toBe(0);
  });

  it('rejects negative and invalid amounts', () => {
    expect(budgetFormSchema.safeParse({ amount: '-1' }).success).toBe(false);
    expect(budgetFormSchema.safeParse({ amount: 'x' }).success).toBe(false);
  });
});

describe('namedBudgetFormSchema', () => {
  const weeks = {
    name: ' Groceries ',
    amount: '120,50',
    categoryIds: [id, id2],
    period: 'weeks' as const,
    intervalWeeks: '2',
    startDate: '2026-12-30',
  };
  const errorsOf = (input: unknown) =>
    namedBudgetFormSchema
      .safeParse(input)
      .error?.issues.map((i) => [i.path.join('.'), i.message]);

  it('turns a weeks budget into cents and the Monday it starts on', () => {
    expect(namedBudgetFormSchema.parse(weeks)).toEqual({
      name: 'Groceries',
      amountCents: 12050,
      categoryIds: [id, id2],
      period: 'weeks',
      intervalWeeks: 2,
      startWeek: '2026-12-28',
    });
  });

  it.each(['month', 'year'] as const)(
    'ignores leftover weeks fields for a %s budget',
    (period) => {
      expect(
        namedBudgetFormSchema.parse({
          ...weeks,
          period,
          intervalWeeks: 'x',
          startDate: '',
        }),
      ).toStrictEqual({
        name: 'Groceries',
        amountCents: 12050,
        categoryIds: [id, id2],
        period,
      });
    },
  );

  it('needs a category', () => {
    expect(errorsOf({ ...weeks, categoryIds: [] })).toEqual([
      ['categoryIds', 'Choose at least one category'],
    ]);
  });

  it.each(['', '0', '53', '1.5'])(
    'rejects %j as the number of weeks',
    (intervalWeeks) => {
      expect(errorsOf({ ...weeks, intervalWeeks })).toEqual([
        ['intervalWeeks', 'Enter a whole number from 1 to 52'],
      ]);
    },
  );

  it.each(['1', '52'])('accepts %s weeks', (intervalWeeks) => {
    expect(errorsOf({ ...weeks, intervalWeeks })).toBeUndefined();
  });

  it('needs a valid start date for weeks', () => {
    expect(errorsOf({ ...weeks, startDate: '2026-02-30' })).toEqual([
      ['startDate', 'Enter a valid date'],
    ]);
  });

  it('needs a name of at most 100 characters and a positive amount', () => {
    expect(errorsOf({ ...weeks, name: '  ', amount: '0' })).toEqual([
      ['name', 'Required'],
      ['amount', 'Amount must be greater than zero'],
    ]);
    expect(errorsOf({ ...weeks, name: 'a'.repeat(101) })).toEqual([
      ['name', 'At most 100 characters'],
    ]);
  });
});
