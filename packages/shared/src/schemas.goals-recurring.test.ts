import { describe, expect, it } from 'vitest';
import {
  contributionFormSchema,
  goalFormSchema,
  recurringFormSchema,
} from './schemas';

const id = '3f2b8a52-2c61-4c0e-9a3e-0d9a3f3f2b8a';
const id2 = '4a2b8a52-2c61-4c0e-9a3e-0d9a3f3f2b8b';

const rule = {
  type: 'expense' as const,
  amount: '13,99',
  sourceId: id,
  categoryId: id2,
  frequency: 'monthly' as const,
  interval: '1',
  dayOfMonth: '',
  weekday: '',
  startDate: '2026-12-15',
  endDate: '',
  note: ' Netflix ',
};

describe('recurringFormSchema', () => {
  it('parses a monthly expense into cents and drops empty optional fields', () => {
    expect(recurringFormSchema.parse(rule)).toEqual({
      type: 'expense',
      amountCents: 1399,
      sourceId: id,
      categoryId: id2,
      frequency: 'monthly',
      interval: 1,
      dayOfMonth: undefined,
      weekday: undefined,
      startDate: '2026-12-15',
      endDate: undefined,
      note: 'Netflix',
      incomeKind: undefined,
    });
  });

  it('keeps dayOfMonth only for monthly and yearly rules', () => {
    expect(
      recurringFormSchema.parse({ ...rule, dayOfMonth: '31' }).dayOfMonth,
    ).toBe(31);
    expect(
      recurringFormSchema.parse({
        ...rule,
        frequency: 'yearly',
        dayOfMonth: '1',
      }).dayOfMonth,
    ).toBe(1);
    expect(
      recurringFormSchema.parse({
        ...rule,
        frequency: 'weekly',
        dayOfMonth: '5',
      }).dayOfMonth,
    ).toBeUndefined();
  });

  it('keeps weekday only for weekly rules', () => {
    expect(
      recurringFormSchema.parse({ ...rule, frequency: 'weekly', weekday: '1' })
        .weekday,
    ).toBe(1);
    expect(
      recurringFormSchema.parse({ ...rule, weekday: '3' }).weekday,
    ).toBeUndefined();
  });

  it('rejects intervals outside 1-1000 and bad days', () => {
    for (const interval of ['0', '1001', '1.5', 'x', '']) {
      const r = recurringFormSchema.safeParse({ ...rule, interval });
      expect(r.success, interval).toBe(false);
    }
    expect(
      recurringFormSchema.safeParse({ ...rule, dayOfMonth: '32' }).success,
    ).toBe(false);
    expect(
      recurringFormSchema.safeParse({
        ...rule,
        frequency: 'weekly',
        weekday: '8',
      }).success,
    ).toBe(false);
  });

  it('requires an end date on or after the start date', () => {
    expect(
      recurringFormSchema.parse({ ...rule, endDate: '2026-12-15' }).endDate,
    ).toBe('2026-12-15');
    const r = recurringFormSchema.safeParse({ ...rule, endDate: '2026-12-14' });
    expect(r.success).toBe(false);
    if (!r.success) expect(r.error.issues[0]?.path).toEqual(['endDate']);
  });

  it('requires an income kind for income rules and drops it for expenses', () => {
    const r = recurringFormSchema.safeParse({ ...rule, type: 'income' });
    expect(r.success).toBe(false);
    if (!r.success) expect(r.error.issues[0]?.path).toEqual(['incomeKind']);
    expect(
      recurringFormSchema.parse({
        ...rule,
        type: 'income',
        incomeKind: 'regular',
      }).incomeKind,
    ).toBe('regular');
    expect(
      recurringFormSchema.parse({ ...rule, incomeKind: 'regular' }).incomeKind,
    ).toBeUndefined();
  });

  it('rejects a zero amount and a missing source', () => {
    expect(
      recurringFormSchema.safeParse({ ...rule, amount: '0' }).success,
    ).toBe(false);
    expect(
      recurringFormSchema.safeParse({ ...rule, sourceId: '' }).success,
    ).toBe(false);
  });
});

describe('goalFormSchema', () => {
  it('parses a goal with and without a deadline', () => {
    expect(
      goalFormSchema.parse({
        name: ' Japan move ',
        target: '5000',
        deadline: '2027-06-30',
      }),
    ).toEqual({
      name: 'Japan move',
      targetCents: 500000,
      deadline: '2027-06-30',
      color: undefined,
      icon: undefined,
    });
    expect(
      goalFormSchema.parse({ name: 'Car', target: '1', deadline: '' }).deadline,
    ).toBeUndefined();
  });

  it('rejects an empty name, a zero target and a bad deadline', () => {
    expect(goalFormSchema.safeParse({ name: '', target: '1' }).success).toBe(
      false,
    );
    expect(goalFormSchema.safeParse({ name: 'A', target: '0' }).success).toBe(
      false,
    );
    expect(
      goalFormSchema.safeParse({
        name: 'A',
        target: '1',
        deadline: '2027-02-30',
      }).success,
    ).toBe(false);
    expect(
      goalFormSchema.safeParse({ name: 'x'.repeat(101), target: '1' }).success,
    ).toBe(false);
  });
});

describe('contributionFormSchema', () => {
  it('signs the amount by direction', () => {
    expect(
      contributionFormSchema.parse({
        direction: 'contribute',
        amount: '50',
        date: '2026-12-15',
        note: '',
      }),
    ).toEqual({ amountCents: 5000, date: '2026-12-15', note: undefined });
    expect(
      contributionFormSchema.parse({
        direction: 'withdraw',
        amount: '12,34',
        date: '2026-12-15',
      }).amountCents,
    ).toBe(-1234);
  });

  it('rejects zero and negative typed amounts', () => {
    for (const amount of ['0', '-5', '']) {
      expect(
        contributionFormSchema.safeParse({
          direction: 'contribute',
          amount,
          date: '2026-12-15',
        }).success,
        amount,
      ).toBe(false);
    }
  });
});
