import { z } from 'zod';
import { isValidLocalDate } from './dates';
import { parseAmountToCents, parseSignedAmountToCents } from './money';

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

export const categoryFormSchema = z.object({
  name: required().max(40, 'At most 40 characters'),
  kind: z.enum(['expense', 'income']),
  color,
  icon: optionalText,
});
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
