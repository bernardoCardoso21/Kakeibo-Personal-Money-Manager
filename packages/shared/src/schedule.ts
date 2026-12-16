import type { Schemas } from '@kakeibo/api-client';

type Rule = Pick<
  Schemas['RecurringRule'],
  | 'frequency'
  | 'interval'
  | 'dayOfMonth'
  | 'weekday'
  | 'startDate'
  | 'endDate'
  | 'nextRunDate'
>;

export const WEEKDAYS = [
  'Monday',
  'Tuesday',
  'Wednesday',
  'Thursday',
  'Friday',
  'Saturday',
  'Sunday',
] as const;

const MONTHS = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
] as const;

function every(interval: number, unit: string): string {
  return interval === 1 ? `Every ${unit}` : `Every ${interval} ${unit}s`;
}

export function describeSchedule(rule: Rule): string {
  const [y = 0, m = 1, d = 1] = rule.startDate.split('-').map(Number);
  const day = rule.dayOfMonth ?? d;
  switch (rule.frequency) {
    case 'daily':
      return every(rule.interval, 'day');
    case 'weekly': {
      const isoWeekday =
        rule.weekday ?? (new Date(Date.UTC(y, m - 1, d)).getUTCDay() || 7);
      return `${every(rule.interval, 'week')} on ${WEEKDAYS[isoWeekday - 1]}`;
    }
    case 'monthly':
      return `${every(rule.interval, 'month')} on day ${day}`;
    case 'yearly':
      return `${every(rule.interval, 'year')} on ${day} ${MONTHS[m - 1]}`;
  }
}

export function isEnded(rule: Rule): boolean {
  return !!rule.endDate && rule.nextRunDate > rule.endDate;
}
