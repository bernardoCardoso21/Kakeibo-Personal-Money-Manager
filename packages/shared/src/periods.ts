import type { Schemas } from '@kakeibo/api-client';
import { addDays, addMonths, isoWeekKey, monthOf } from './dates';

export type PeriodKind = 'day' | 'week' | 'month';

const DAY_MS = 86_400_000;

function utc(date: string): Date {
  const [y = 0, m = 1, d = 1] = date.split('-').map(Number);
  return new Date(Date.UTC(y, m - 1, d));
}

export function weekStart(weekKey: string): string {
  const [yearPart = '0', weekPart = '1'] = weekKey.split('-W');
  const year = Number(yearPart);
  const jan4 = Date.UTC(year, 0, 4);
  const jan4Weekday = new Date(jan4).getUTCDay() || 7;
  const monday = jan4 - (jan4Weekday - 1) * DAY_MS;
  return new Date(monday + (Number(weekPart) - 1) * 7 * DAY_MS)
    .toISOString()
    .slice(0, 10);
}

export function periodKeyOf(kind: PeriodKind, date: string): string {
  switch (kind) {
    case 'day':
      return date;
    case 'week':
      return isoWeekKey(date);
    case 'month':
      return monthOf(date);
  }
}

export function shiftPeriod(kind: PeriodKind, key: string, n: number): string {
  switch (kind) {
    case 'day':
      return addDays(key, n);
    case 'week':
      return isoWeekKey(addDays(weekStart(key), 7 * n));
    case 'month':
      return addMonths(key, n);
  }
}

function fmt(date: string, options: Intl.DateTimeFormatOptions): string {
  return utc(date).toLocaleDateString('en-GB', { ...options, timeZone: 'UTC' });
}

function rangeLabel(start: string, end: string): string {
  const sameMonth = start.slice(0, 7) === end.slice(0, 7);
  const sameYear = start.slice(0, 4) === end.slice(0, 4);
  const endText = fmt(end, { day: 'numeric', month: 'short', year: 'numeric' });
  if (sameMonth) return `${utc(start).getUTCDate()}–${endText}`;
  if (sameYear) {
    return `${fmt(start, { day: 'numeric', month: 'short' })} – ${endText}`;
  }
  return `${fmt(start, { day: 'numeric', month: 'short', year: 'numeric' })} – ${endText}`;
}

function monthLabel(date: string): string {
  return fmt(date, { month: 'long', year: 'numeric' });
}

export function periodLabel(kind: PeriodKind, key: string): string {
  switch (kind) {
    case 'day':
      return fmt(key, {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
        year: 'numeric',
      }).replace(/^(\w+) /, '$1, ');
    case 'week': {
      const start = weekStart(key);
      const week = Number(key.split('-W')[1]);
      return `Week ${week} · ${rangeLabel(start, addDays(start, 6))}`;
    }
    case 'month':
      return monthLabel(`${key}-01`);
  }
}

export function mondayOf(date: string): string {
  return weekStart(isoWeekKey(date));
}

export function budgetPeriodLabel(
  period: Schemas['NamedBudgetPeriod'],
  from: string,
  to: string,
): string {
  switch (period) {
    case 'weeks':
      return rangeLabel(from, to);
    case 'month':
      return monthLabel(from);
    case 'year':
      return from.slice(0, 4);
  }
}

export function budgetRepeatLabel(
  period: Schemas['NamedBudgetPeriod'],
  intervalWeeks = 1,
): string {
  switch (period) {
    case 'weeks':
      return intervalWeeks === 1
        ? 'Every week'
        : `Every ${intervalWeeks} weeks`;
    case 'month':
      return 'Monthly';
    case 'year':
      return 'Yearly';
  }
}
