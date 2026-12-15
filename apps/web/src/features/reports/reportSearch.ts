import {
  isoWeekKey,
  isValidLocalDate,
  periodKeyOf,
  weekStart,
  type PeriodKind,
} from '@kakeibo/shared';

export interface ReportPeriod {
  period: PeriodKind;
  key: string;
}

const KINDS: readonly PeriodKind[] = ['day', 'week', 'month'];

function isValidKey(kind: PeriodKind, key: string): boolean {
  switch (kind) {
    case 'day':
      return isValidLocalDate(key);
    case 'week':
      return /^\d{4}-W\d{2}$/.test(key) && isoWeekKey(weekStart(key)) === key;
    case 'month':
      return /^\d{4}-(0[1-9]|1[0-2])$/.test(key);
  }
}

export function normalizeReportSearch(
  search: { period?: unknown; key?: unknown },
  today: string,
): ReportPeriod {
  const period = KINDS.includes(search.period as PeriodKind)
    ? (search.period as PeriodKind)
    : 'month';
  const key =
    typeof search.key === 'string' && isValidKey(period, search.key)
      ? search.key
      : periodKeyOf(period, today);
  return { period, key };
}

function periodStart({ period, key }: ReportPeriod): string {
  switch (period) {
    case 'day':
      return key;
    case 'week':
      return weekStart(key);
    case 'month':
      return `${key}-01`;
  }
}

export function switchPeriodKind(
  from: ReportPeriod,
  to: PeriodKind,
  today: string,
): ReportPeriod {
  const anchor =
    periodKeyOf(from.period, today) === from.key ? today : periodStart(from);
  return { period: to, key: periodKeyOf(to, anchor) };
}
