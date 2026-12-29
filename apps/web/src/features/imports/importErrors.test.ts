import { ApiError } from '@kakeibo/shared';
import { describe, expect, it } from 'vitest';
import { importErrorMessage } from './importErrors';

const invalid = (field: string, message: string) =>
  new ApiError(400, {
    title: 'Bad Request',
    detail: 'The request is invalid.',
    errors: [{ field, message }],
  });
const conflict = (detail: string) =>
  new ApiError(409, { title: 'Conflict', detail });

describe('importErrorMessage', () => {
  it.each([
    ['content', 'has no data rows', 'The file has no data rows.'],
    [
      'mapping.debitColumn',
      'must not be negative',
      'The debit column must not be negative.',
    ],
    ['mapping.later', 'is required', 'One of the column settings is required.'],
    [
      'rows',
      'must have 1 to 5000 rows',
      'The import must have 1 to 5000 rows.',
    ],
    ['later', 'is required', 'One of the values is required.'],
    [
      'rows[1].addsToBudget',
      'only applies to extra incomes',
      'Line 9: the budget option only applies to extra incomes.',
    ],
    [
      'rows[1].key',
      'must not repeat',
      'Line 9: the row identifier must not repeat.',
    ],
    ['rows[1].later', 'is required', 'Line 9: one of the values is required.'],
    [
      'rows[7].categoryId',
      'is required',
      'One of the rows: the category is required.',
    ],
  ])('puts %s in words', (field, message, want) => {
    expect(importErrorMessage(invalid(field, message), [4, 9])).toBe(want);
  });

  it.each([
    ['rows[1]: The category is archived.', 'Line 9: The category is archived.'],
    [
      'rows[7]: The category is archived.',
      'One of the rows: The category is archived.',
    ],
    ['The source is archived.', 'The source is archived.'],
  ])('puts the conflict %s in words', (detail, want) => {
    expect(importErrorMessage(conflict(detail), [4, 9])).toBe(want);
  });
});
