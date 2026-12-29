import type { Schemas } from '@kakeibo/api-client';
import { formatMoney } from '@kakeibo/shared';
import { memo } from 'react';
import { Badge } from '@/components/ui/badge';
import { NativeSelect } from '@/components/ui/input';
import { longDate } from '@/lib/amounts';
import {
  entryType,
  isRead,
  isTickable,
  rowValues,
  type PreviewRow,
  type ReadRow,
  type RowEdit,
} from './importRows';

export interface RowChoices {
  categories: Record<Schemas['CategoryKind'], Schemas['Category'][]>;
  otherSources: Schemas['Source'][];
}

export interface RowActions {
  onTick: (index: number, ticked: boolean) => void;
  onEdit: (index: number, edit: RowEdit) => void;
}

// Memoized because a file can have thousands of rows on screen.
export const ReviewRow = memo(function ReviewRow({
  row,
  index,
  ticked,
  edit,
  choices,
  onTick,
  onEdit,
}: {
  row: PreviewRow;
  index: number;
  ticked: boolean;
  edit?: RowEdit;
  choices: RowChoices;
} & RowActions) {
  const name = [row.description, `line ${row.line}`].filter(Boolean).join(', ');
  const cents = row.amount?.amountCents ?? 0;
  return (
    <li
      tabIndex={-1}
      className="flex gap-3 rounded-xl border bg-card p-4 sm:rounded-none sm:border-0 sm:px-4 sm:py-3"
    >
      <input
        type="checkbox"
        aria-label={`Import ${name}`}
        className="mt-0.5 size-5 shrink-0"
        checked={ticked}
        disabled={!isTickable(row)}
        onChange={(e) => onTick(index, e.target.checked)}
      />
      <div className="grid min-w-0 flex-1 gap-3 lg:flex lg:items-center">
        <div className="flex min-w-0 flex-1 items-start justify-between gap-3">
          <div className="min-w-0">
            <p className="font-medium break-words">
              {isRead(row) ? row.description || 'No description' : row.error}
            </p>
            <p className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs text-muted-foreground">
              <span>
                {row.date ? `${longDate(row.date)} · ` : ''}Line {row.line}
              </span>
              <Status row={row} />
            </p>
          </div>
          {isRead(row) ? (
            <span
              className={`tabular shrink-0 font-medium ${cents > 0 ? 'text-success' : ''}`}
            >
              {cents > 0 ? '+' : ''}
              {formatMoney(cents)}
            </span>
          ) : null}
        </div>
        {isTickable(row) ? (
          <RowControls
            row={row}
            name={name}
            edit={edit}
            choices={choices}
            onEdit={(next) => onEdit(index, next)}
          />
        ) : null}
      </div>
    </li>
  );
});

function Status({ row }: { row: PreviewRow }) {
  switch (row.status) {
    case 'new':
      return <Badge>New</Badge>;
    case 'imported':
      return <Badge>Already imported</Badge>;
    case 'error':
      return <Badge className="text-destructive">Error</Badge>;
    case 'possibleDuplicate': {
      const { date, note } = row.duplicateOf ?? {};
      const day = date ? longDate(date) : '';
      return (
        <span className="font-medium text-warning">
          {note
            ? `Possible duplicate of ${day} “${note}”`
            : `Possible duplicate of a transaction on ${day}`}
        </span>
      );
    }
  }
}

function RowControls({
  row,
  name,
  edit,
  choices,
  onEdit,
}: {
  row: ReadRow;
  name: string;
  edit?: RowEdit;
  choices: RowChoices;
  onEdit: (edit: RowEdit) => void;
}) {
  const entry = entryType(row);
  const values = rowValues(row, edit);
  const categories = choices.categories[entry];
  return (
    <div className="grid gap-2 sm:grid-cols-3 lg:w-96 lg:shrink-0">
      <NativeSelect
        aria-label={`Type of ${name}`}
        value={values.type}
        onChange={(e) =>
          onEdit(e.target.value === 'transfer' ? { type: 'transfer' } : {})
        }
      >
        <option value={entry}>
          {entry === 'expense' ? 'Expense' : 'Income'}
        </option>
        <option value="transfer">Transfer</option>
      </NativeSelect>
      {values.type === 'transfer' ? (
        <NativeSelect
          aria-label={`Other source for ${name}`}
          className="sm:col-span-2"
          value={values.otherSourceId ?? ''}
          onChange={(e) =>
            onEdit({
              type: 'transfer',
              otherSourceId: e.target.value || undefined,
            })
          }
        >
          <option value="">Choose a source</option>
          {choices.otherSources.map((s) => (
            <option key={s.id} value={s.id}>
              {s.name}
            </option>
          ))}
        </NativeSelect>
      ) : (
        <NativeSelect
          aria-label={`Category for ${name}`}
          className={values.type === 'expense' ? 'sm:col-span-2' : ''}
          value={values.categoryId ?? ''}
          onChange={(e) => onEdit({ ...edit, categoryId: e.target.value })}
        >
          {categories.some((c) => c.id === values.categoryId) ? null : (
            <option value={values.categoryId ?? ''} disabled>
              Choose a category
            </option>
          )}
          {categories.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </NativeSelect>
      )}
      {values.type === 'income' ? (
        <NativeSelect
          aria-label={`Income kind of ${name}`}
          value={values.incomeKind}
          onChange={(e) =>
            onEdit({
              ...edit,
              incomeKind: e.target.value as Schemas['IncomeKind'],
              addsToBudget: undefined,
            })
          }
        >
          <option value="regular">Regular</option>
          <option value="extra">Extra</option>
        </NativeSelect>
      ) : null}
      {values.type === 'income' && values.incomeKind === 'extra' ? (
        <label className="flex items-center gap-2 text-sm sm:col-span-3">
          <input
            type="checkbox"
            aria-label={`Adds to budget: ${name}`}
            checked={values.addsToBudget}
            onChange={(e) =>
              onEdit({ ...edit, addsToBudget: e.target.checked })
            }
          />
          Adds to budget
        </label>
      ) : null}
    </div>
  );
}
