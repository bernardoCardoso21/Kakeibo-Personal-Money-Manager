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

export function shortDate(date: string): string {
  const [y = 0, m = 1, d = 1] = date.split('-').map(Number);
  return new Date(Date.UTC(y, m - 1, d)).toLocaleDateString('en-GB', {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    timeZone: 'UTC',
  });
}
