import { describe, expect, it } from 'vitest';
import {
  adjustFormSchema,
  budgetFormSchema,
  categoryFormSchema,
  loginFormSchema,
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
