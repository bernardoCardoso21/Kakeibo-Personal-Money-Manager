import { z } from 'zod';
import { isValidLocalDate } from './dates';
import { parseAmountToCents, parseSignedAmountToCents } from './money';
import { mondayOf } from './periods';

const AMOUNT_MESSAGE = 'Enter a valid amount, like 12,50';
const HEX = /^#[0-9a-fA-F]{6}$/;

const text = z.string().trim();
const required = (message = 'Required') => text.min(1, message);
const optionalText = text.optional().transform((v) => (v ? v : undefined));
const color = z.string().regex(HEX, 'Use a hex colour like #0ea5e9').optional();
const date = z.string().refine(isValidLocalDate, 'Enter a valid date');

const signedAmount = z
  .string()
  .refine((v) => parseSignedAmountToCents(v) !== null, AMOUNT_MESSAGE);
const positiveAmount = z
  .string()
  .refine((v) => parseAmountToCents(v) !== null, AMOUNT_MESSAGE)
  .refine(
    (v) => (parseAmountToCents(v) ?? 0) > 0,
    'Amount must be greater than zero',
  );

const sourceKinds = [
  'bank',
  'marketplace',
  'platform',
  'cash',
  'savings',
] as const;

export const loginFormSchema = z.object({
  email: z.email('Enter a valid email'),
  password: z.string().min(1, 'Required'),
});
export type LoginForm = z.infer<typeof loginFormSchema>;

export const sourceFormSchema = z
  .object({
    name: required(),
    kind: z.enum(sourceKinds),
    openingBalance: z
      .string()
      .refine(
        (v) => v.trim() === '' || parseSignedAmountToCents(v) !== null,
        AMOUNT_MESSAGE,
      ),
    color,
    icon: optionalText,
  })
  .transform(({ openingBalance, ...rest }) => ({
    ...rest,
    openingBalanceCents:
      openingBalance.trim() === ''
        ? 0
        : (parseSignedAmountToCents(openingBalance) ?? 0),
  }));
export type SourceFormInput = z.input<typeof sourceFormSchema>;
export type SourceFormValues = z.output<typeof sourceFormSchema>;

export const adjustFormSchema = z
  .object({
    actualBalance: signedAmount,
    date: date.optional(),
    note: optionalText,
  })
  .transform(({ actualBalance, ...rest }) => ({
    ...rest,
    actualBalanceCents: parseSignedAmountToCents(actualBalance) ?? 0,
  }));
export type AdjustFormInput = z.input<typeof adjustFormSchema>;
export type AdjustFormValues = z.output<typeof adjustFormSchema>;

export const transactionFormSchema = z
  .object({
    type: z.enum(['expense', 'income']),
    amount: positiveAmount,
    date,
    sourceId: required(),
    categoryId: required(),
    incomeKind: z.preprocess(
      (v) => (v === null || v === '' ? undefined : v),
      z.enum(['regular', 'extra']).optional(),
    ),
    addsToBudget: z.boolean().optional(),
    note: optionalText,
  })
  .superRefine((v, ctx) => {
    if (v.type === 'income' && !v.incomeKind) {
      ctx.addIssue({
        code: 'custom',
        message: 'Choose regular or extra',
        path: ['incomeKind'],
      });
    }
  })
  .transform(({ amount, incomeKind, addsToBudget, ...rest }) => {
    const isIncome = rest.type === 'income';
    return {
      ...rest,
      amountCents: parseAmountToCents(amount) ?? 0,
      incomeKind: isIncome ? incomeKind : undefined,
      addsToBudget:
        isIncome && incomeKind === 'extra' ? (addsToBudget ?? true) : false,
    };
  });
export type TransactionFormInput = z.input<typeof transactionFormSchema>;
export type TransactionFormValues = z.output<typeof transactionFormSchema>;

export const transferFormSchema = z
  .object({
    fromSourceId: required(),
    toSourceId: required(),
    amount: positiveAmount,
    date,
    note: optionalText,
  })
  .superRefine((v, ctx) => {
    if (v.fromSourceId && v.fromSourceId === v.toSourceId) {
      ctx.addIssue({
        code: 'custom',
        message: 'Choose a different source',
        path: ['toSourceId'],
      });
    }
  })
  .transform(({ amount, ...rest }) => ({
    ...rest,
    amountCents: parseAmountToCents(amount) ?? 0,
  }));
export type TransferFormInput = z.input<typeof transferFormSchema>;
export type TransferFormValues = z.output<typeof transferFormSchema>;

// Two decimals of a percent are basis points, just as two decimals of a euro are cents.
const parseRateToBps = (v = '') => parseAmountToCents(v.replace('%', ''));

export const categoryFormSchema = z
  .object({
    name: required().max(40, 'At most 40 characters'),
    kind: z.enum(['expense', 'income']),
    color,
    icon: optionalText,
    taxed: z.boolean().optional(),
    taxRate: z.string().optional(),
    taxFrom: z.string().optional(),
  })
  .superRefine((v, ctx) => {
    if (!v.taxed) return;
    const bps = parseRateToBps(v.taxRate);
    if (v.kind === 'income' && (bps === null || bps < 1 || bps > 10_000)) {
      ctx.addIssue({
        code: 'custom',
        message: 'Enter a rate from 0,01 to 100, like 25 or 11,5',
        path: ['taxRate'],
      });
    }
    if (!isValidLocalDate(v.taxFrom ?? '')) {
      ctx.addIssue({
        code: 'custom',
        message: 'Enter a valid date',
        path: ['taxFrom'],
      });
    }
  })
  .transform(({ taxed, taxRate, taxFrom = '', ...rest }) => ({
    ...rest,
    tax: !taxed
      ? undefined
      : rest.kind === 'income'
        ? { rateBps: parseRateToBps(taxRate) ?? 0, from: taxFrom }
        : { from: taxFrom },
  }));
export type CategoryFormInput = z.input<typeof categoryFormSchema>;
export type CategoryFormValues = z.output<typeof categoryFormSchema>;

export const budgetFormSchema = z
  .object({
    amount: z
      .string()
      .refine((v) => parseAmountToCents(v) !== null, AMOUNT_MESSAGE),
  })
  .transform(({ amount }) => ({
    amountCents: parseAmountToCents(amount) ?? 0,
  }));
export type BudgetFormInput = z.input<typeof budgetFormSchema>;
export type BudgetFormValues = z.output<typeof budgetFormSchema>;

const optionalDate = z
  .string()
  .optional()
  .refine((v) => !v || isValidLocalDate(v), 'Enter a valid date')
  .transform((v) => (v ? v : undefined));

function optionalIntIn(min: number, max: number, message: string) {
  return z
    .string()
    .optional()
    .refine(
      (v) => !v || (/^\d+$/.test(v.trim()) && +v >= min && +v <= max),
      message,
    )
    .transform((v) => (v && v.trim() ? Number(v) : undefined));
}

export const recurringFormSchema = z
  .object({
    type: z.enum(['expense', 'income']),
    amount: positiveAmount,
    sourceId: required(),
    categoryId: required(),
    incomeKind: z.preprocess(
      (v) => (v === null || v === '' ? undefined : v),
      z.enum(['regular', 'extra']).optional(),
    ),
    frequency: z.enum(['daily', 'weekly', 'monthly', 'yearly']),
    interval: z
      .string()
      .refine(
        (v) => /^\d+$/.test(v.trim()) && +v >= 1 && +v <= 1000,
        'Enter a whole number from 1 to 1000',
      ),
    dayOfMonth: optionalIntIn(1, 31, 'Enter a day from 1 to 31'),
    weekday: optionalIntIn(1, 7, 'Choose a weekday'),
    startDate: date,
    endDate: optionalDate,
    note: optionalText,
  })
  .superRefine((v, ctx) => {
    if (v.type === 'income' && !v.incomeKind) {
      ctx.addIssue({
        code: 'custom',
        message: 'Choose regular or extra',
        path: ['incomeKind'],
      });
    }
    if (v.endDate && v.endDate < v.startDate) {
      ctx.addIssue({
        code: 'custom',
        message: 'End date must be on or after the start date',
        path: ['endDate'],
      });
    }
  })
  .transform(
    ({ amount, interval, dayOfMonth, weekday, incomeKind, ...rest }) => {
      const monthlyOrYearly =
        rest.frequency === 'monthly' || rest.frequency === 'yearly';
      return {
        ...rest,
        amountCents: parseAmountToCents(amount) ?? 0,
        interval: Number(interval),
        dayOfMonth: monthlyOrYearly ? dayOfMonth : undefined,
        weekday: rest.frequency === 'weekly' ? weekday : undefined,
        incomeKind: rest.type === 'income' ? incomeKind : undefined,
      };
    },
  );
export type RecurringFormInput = z.input<typeof recurringFormSchema>;
export type RecurringFormValues = z.output<typeof recurringFormSchema>;

export const goalFormSchema = z
  .object({
    name: required().max(100, 'At most 100 characters'),
    target: positiveAmount,
    deadline: optionalDate,
    color,
    icon: optionalText,
  })
  .transform(({ target, ...rest }) => ({
    ...rest,
    targetCents: parseAmountToCents(target) ?? 0,
  }));
export type GoalFormInput = z.input<typeof goalFormSchema>;
export type GoalFormValues = z.output<typeof goalFormSchema>;

export const contributionFormSchema = z
  .object({
    direction: z.enum(['contribute', 'withdraw']),
    amount: positiveAmount,
    date,
    note: optionalText,
  })
  .transform(({ direction, amount, ...rest }) => {
    const cents = parseAmountToCents(amount) ?? 0;
    return {
      ...rest,
      amountCents: direction === 'withdraw' ? -cents : cents,
    };
  });
export type ContributionFormInput = z.input<typeof contributionFormSchema>;
export type ContributionFormValues = z.output<typeof contributionFormSchema>;

export const namedBudgetFormSchema = z
  .object({
    name: required().max(100, 'At most 100 characters'),
    amount: positiveAmount,
    categoryIds: z.array(z.string()).min(1, 'Choose at least one category'),
    period: z.enum(['weeks', 'month', 'year']),
    intervalWeeks: z.string(),
    startDate: z.string(),
  })
  .superRefine((v, ctx) => {
    if (v.period !== 'weeks') return;
    const interval = v.intervalWeeks.trim();
    if (!/^\d+$/.test(interval) || +interval < 1 || +interval > 52) {
      ctx.addIssue({
        code: 'custom',
        message: 'Enter a whole number from 1 to 52',
        path: ['intervalWeeks'],
      });
    }
    if (!isValidLocalDate(v.startDate)) {
      ctx.addIssue({
        code: 'custom',
        message: 'Enter a valid date',
        path: ['startDate'],
      });
    }
  })
  .transform(({ amount, intervalWeeks, startDate, ...rest }) => ({
    ...rest,
    amountCents: parseAmountToCents(amount) ?? 0,
    ...(rest.period === 'weeks'
      ? {
          intervalWeeks: Number(intervalWeeks),
          startWeek: mondayOf(startDate),
        }
      : {}),
  }));
export type NamedBudgetFormInput = z.input<typeof namedBudgetFormSchema>;
export type NamedBudgetFormValues = z.output<typeof namedBudgetFormSchema>;
