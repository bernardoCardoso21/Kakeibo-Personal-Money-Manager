import { ApiError } from '@kakeibo/shared';
import { errorMessage } from '@/components/form';

const FILE_FIELDS: Record<string, string> = {
  content: 'The file',
  fileName: 'The file name',
  sourceId: 'The source',
};

const ROW_FIELDS: Record<string, string> = {
  type: 'the type',
  date: 'the date',
  'amount.amountCents': 'the amount',
  note: 'the description',
  categoryId: 'the category',
  incomeKind: 'the income kind',
  otherSourceId: 'the other source',
};

// The server counts rows from 0 in the list it was sent; `lines` holds the file line of each of them.
export function importErrorMessage(
  error: unknown,
  lines: number[] = [],
): string {
  if (!(error instanceof ApiError)) return errorMessage(error);
  const invalid = error.problem?.errors?.[0];
  if (invalid) {
    const { field, message } = invalid;
    const [, index, name = ''] = /^rows\[(\d+)\]\.(.+)$/.exec(field) ?? [];
    const line = lines[Number(index)];
    return line === undefined
      ? `${FILE_FIELDS[field] ?? field} ${message}.`
      : `Line ${line}: ${ROW_FIELDS[name] ?? name} ${message}.`;
  }
  return errorMessage(error).replace(/^rows\[(\d+)\](?=: )/, (match, index) => {
    const line = lines[Number(index)];
    return line === undefined ? match : `Line ${line}`;
  });
}
