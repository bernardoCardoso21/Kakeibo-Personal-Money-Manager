import type { Schemas } from '@kakeibo/api-client';
import { formatMoney } from '@kakeibo/shared';

type Signed = Pick<Schemas['Transaction'], 'type' | 'amount' | 'direction'>;

export function signedAmount(tx: Signed): { text: string; className: string } {
  const cents = tx.amount.amountCents;
  if (tx.type === 'expense')
    return { text: formatMoney(-cents), className: '' };
  if (tx.type === 'income')
    return { text: `+${formatMoney(cents)}`, className: 'text-success' };
  if (tx.type === 'adjustment') {
    return tx.direction === 'decrease'
      ? { text: formatMoney(-cents), className: 'text-muted-foreground' }
      : { text: `+${formatMoney(cents)}`, className: 'text-muted-foreground' };
  }
  return { text: formatMoney(cents), className: 'text-muted-foreground' };
}

const WEEKDAY = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const MONTH = [
  'Jan',
  'Feb',
  'Mar',
  'Apr',
  'May',
  'Jun',
  'Jul',
  'Aug',
  'Sep',
  'Oct',
  'Nov',
  'Dec',
];

const euros = new Intl.NumberFormat('pt-PT', {
  style: 'currency',
  currency: 'EUR',
  notation: 'compact',
  minimumFractionDigits: 0,
  maximumFractionDigits: 1,
});

export function compactEuros(value: number): string {
  return euros.format(value);
}

export function monthYear(month: string): string {
  return `${MONTH[Number(month.slice(5)) - 1]} ${month.slice(0, 4)}`;
}

// Built by hand: ICU versions disagree on the comma after the weekday.
export function shortDate(date: string): string {
  const [y = 0, m = 1, d = 1] = date.split('-').map(Number);
  const weekday = WEEKDAY[new Date(Date.UTC(y, m - 1, d)).getUTCDay()];
  return `${weekday}, ${d} ${MONTH[m - 1]}`;
}

export function dayMonthYear(date: string): string {
  return longDate(date).split(', ')[1] ?? date;
}

export function longDate(date: string): string {
  return `${shortDate(date)} ${date.slice(0, 4)}`;
}
