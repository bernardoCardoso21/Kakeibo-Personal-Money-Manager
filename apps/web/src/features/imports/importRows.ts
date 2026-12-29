import type { Schemas } from '@kakeibo/api-client';

export type PreviewRow = Schemas['ImportPreviewRow'];
type ImportRow = Schemas['ImportRow'];

// Error rows have none of these fields.
export type ReadRow = PreviewRow &
  Required<Pick<PreviewRow, 'key' | 'date' | 'amount'>>;

export type RowEdit = Partial<
  Pick<
    ImportRow,
    'type' | 'categoryId' | 'incomeKind' | 'addsToBudget' | 'otherSourceId'
  >
>;
export type Edits = Record<number, RowEdit>;
export type Ticks = Record<number, boolean>;

export function isRead(row: PreviewRow): row is ReadRow {
  return row.status !== 'error';
}

export function entryType(row: ReadRow): 'expense' | 'income' {
  return row.amount.amountCents < 0 ? 'expense' : 'income';
}

export function rowValues(row: ReadRow, edit: RowEdit = {}) {
  const type = edit.type ?? entryType(row);
  if (type === 'transfer') return { type, otherSourceId: edit.otherSourceId };
  const categoryId = edit.categoryId ?? row.categoryId;
  if (type === 'expense') return { type, categoryId };
  const incomeKind = edit.incomeKind ?? row.incomeKind ?? 'regular';
  return {
    type,
    categoryId,
    incomeKind,
    ...(incomeKind === 'extra'
      ? { addsToBudget: edit.addsToBudget ?? false }
      : {}),
  };
}

export interface TickedRow {
  row: ReadRow;
  index: number;
}

export function isTickable(row: PreviewRow): row is ReadRow {
  return row.status === 'new' || row.status === 'possibleDuplicate';
}

export function isTicked(row: PreviewRow, index: number, ticks: Ticks) {
  return isTickable(row) && (ticks[index] ?? row.status === 'new');
}

export function tickedRows(rows: PreviewRow[], ticks: Ticks): TickedRow[] {
  return rows.flatMap((row, index) =>
    isTickable(row) && isTicked(row, index, ticks) ? [{ row, index }] : [],
  );
}

export function toImportRow(row: ReadRow, edit?: RowEdit): ImportRow {
  return {
    key: row.key,
    date: row.date,
    amount: row.amount,
    ...(row.description ? { note: row.description } : {}),
    ...rowValues(row, edit),
  };
}

export function count(n: number, one: string, many = `${one}s`): string {
  return `${n} ${n === 1 ? one : many}`;
}
