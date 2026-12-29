export const MONTH_CHOICES = [3, 6, 12] as const;
export type MonthChoice = (typeof MONTH_CHOICES)[number];

export function normalizeMonths(value: unknown): MonthChoice {
  return MONTH_CHOICES.find((n) => n === Number(value)) ?? 6;
}
