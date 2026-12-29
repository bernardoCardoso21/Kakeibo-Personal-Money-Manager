import { ApiError } from '@kakeibo/shared';
import { errorMessage } from '@/components/form';

const FILE_FIELDS: Record<string, string> = {
  content: 'The file',
  fileName: 'The file name',
  sourceId: 'The source',
  rows: 'The import',
  'mapping.delimiter': 'The delimiter',
  'mapping.headerLine': 'The header line',
  'mapping.dateColumn': 'The date column',
  'mapping.dateFormat': 'The date format',
  'mapping.descriptionColumn': 'The description column',
  'mapping.decimalSeparator': 'The number format',
  'mapping.amountColumn': 'The amount column',
  'mapping.debitColumn': 'The debit column',
  'mapping.creditColumn': 'The credit column',
};

const ROW_FIELDS: Record<string, string> = {
  key: 'the row identifier',
  type: 'the type',
  date: 'the date',
  'amount.amountCents': 'the amount',
  note: 'the description',
  categoryId: 'the category',
  incomeKind: 'the income kind',
  addsToBudget: 'the budget option',
  otherSourceId: 'the other source',
};

function fileField(field: string): string {
  return (
    FILE_FIELDS[field] ??
    (field.startsWith('mapping.')
      ? 'One of the column settings'
      : 'One of the values')
  );
}

// The server counts rows from 0 in the list it was sent; `lines` holds the file line of each of them.
export function importErrorMessage(
  error: unknown,
  lines: number[] = [],
): string {
  if (!(error instanceof ApiError)) return errorMessage(error);
  const place = (index: string) => {
    const line = lines[Number(index)];
    return line === undefined ? 'One of the rows' : `Line ${line}`;
  };
  const invalid = error.problem?.errors?.[0];
  if (invalid) {
    const { field, message } = invalid;
    const [, index, name = ''] = /^rows\[(\d+)\]\.(.+)$/.exec(field) ?? [];
    return index === undefined
      ? `${fileField(field)} ${message}.`
      : `${place(index)}: ${ROW_FIELDS[name] ?? 'one of the values'} ${message}.`;
  }
  return errorMessage(error).replace(
    /^rows\[(\d+)\](?=: )/,
    (_, index: string) => place(index),
  );
}
