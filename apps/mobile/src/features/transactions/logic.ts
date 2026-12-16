import type { Schemas } from '@kakeibo/api-client';
import { dayHeading, formatMoney } from '@kakeibo/shared';

type Transaction = Schemas['Transaction'];

export interface DaySection {
  date: string;
  title: string;
  data: Transaction[];
}

export function groupByDay(items: Transaction[], today: string): DaySection[] {
  const sections: DaySection[] = [];
  for (const tx of items) {
    const last = sections[sections.length - 1];
    if (last?.date === tx.date) last.data.push(tx);
    else
      sections.push({
        date: tx.date,
        title: dayHeading(tx.date, today),
        data: [tx],
      });
  }
  return sections;
}

export function signedAmount(
  tx: Pick<Transaction, 'type' | 'amount' | 'direction'>,
): string {
  const cents = tx.amount.amountCents;
  if (tx.type === 'expense') return formatMoney(-cents);
  if (tx.type === 'income') return `+${formatMoney(cents)}`;
  if (tx.type === 'adjustment') {
    return tx.direction === 'decrease'
      ? formatMoney(-cents)
      : `+${formatMoney(cents)}`;
  }
  return formatMoney(cents);
}

export type RestoreRequest =
  | { kind: 'transaction'; body: Schemas['TransactionCreate'] }
  | { kind: 'transfer'; body: Schemas['TransferCreate'] };

export function restoreRequest(tx: Transaction): RestoreRequest | null {
  const note = tx.note ? { note: tx.note } : {};
  if (tx.type === 'transfer' && tx.toSourceId) {
    return {
      kind: 'transfer',
      body: {
        fromSourceId: tx.sourceId,
        toSourceId: tx.toSourceId,
        amount: tx.amount,
        date: tx.date,
        ...note,
      },
    };
  }
  if ((tx.type === 'expense' || tx.type === 'income') && tx.categoryId) {
    return {
      kind: 'transaction',
      body: {
        type: tx.type,
        amount: tx.amount,
        date: tx.date,
        sourceId: tx.sourceId,
        categoryId: tx.categoryId,
        ...(tx.incomeKind ? { incomeKind: tx.incomeKind } : {}),
        ...(tx.incomeKind === 'extra' ? { addsToBudget: tx.addsToBudget } : {}),
        ...note,
      },
    };
  }
  return null;
}
