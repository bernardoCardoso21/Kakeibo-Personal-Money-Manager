import { useEffect, useRef, useState } from 'react';
import { toast } from 'sonner';
import { FormError } from '@/components/form';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { Field } from '@/components/ui/field';
import { NativeSelect } from '@/components/ui/input';
import {
  count,
  isTicked,
  rowValues,
  tickedRows,
  type Edits,
  type PreviewRow,
  type Ticks,
} from './importRows';
import { ReviewRow, type RowActions, type RowChoices } from './ReviewRow';
import { StepHeading } from './StepHeading';

type Status = PreviewRow['status'];

const PAGE = 100;
const STATUSES: { status: Status; label: string }[] = [
  { status: 'new', label: 'New' },
  { status: 'possibleDuplicate', label: 'Possible duplicates' },
  { status: 'imported', label: 'Already imported' },
  { status: 'error', label: 'Errors' },
];

function lineList(lines: number[]): string {
  const shown = lines.slice(0, 5).join(', ');
  return lines.length > 5 ? `${shown} and ${lines.length - 5} more` : shown;
}

export function ReviewTable({
  rows,
  ticks,
  edits,
  choices,
  categoriesLoaded,
  sourceGone,
  sending,
  error,
  focusOnMount,
  onTick,
  onEdit,
  onBulkCategory,
  onEditColumns,
  onImport,
}: {
  rows: PreviewRow[];
  ticks: Ticks;
  edits: Edits;
  choices: RowChoices;
  categoriesLoaded: boolean;
  sourceGone: boolean;
  sending: boolean;
  error: string | null;
  focusOnMount: boolean;
  onBulkCategory: (indexes: number[], categoryId: string) => void;
  onEditColumns: () => void;
  onImport: () => void;
} & RowActions) {
  const [filter, setFilter] = useState<Status | ''>('');
  const [limit, setLimit] = useState(PAGE);
  const [bulk, setBulk] = useState('');
  const list = useRef<HTMLUListElement>(null);
  const refusal = useRef<HTMLDivElement>(null);
  const seenError = useRef(error);

  // Sending disables the Import button, which drops the focus it had.
  // An error from before this step was opened again keeps the focus on the heading.
  useEffect(() => {
    if (error && error !== seenError.current) refusal.current?.focus();
    seenError.current = error;
  }, [error]);

  // "Show more" may go away with the focus it had.
  useEffect(() => {
    const first = list.current?.children[limit - PAGE];
    if (limit > PAGE && first instanceof HTMLElement) first.focus();
  }, [limit]);

  const totals = (status: Status) =>
    rows.filter((row) => row.status === status).length;
  const visible = rows.flatMap((row, index) =>
    !filter || row.status === filter ? [{ row, index }] : [],
  );
  const ticked = tickedRows(rows, ticks);

  const noCategory: number[] = [];
  const noOtherSource: number[] = [];
  for (const { row, index } of ticked) {
    const values = rowValues(row, edits[index]);
    if (values.type === 'transfer') {
      if (!choices.otherSources.some((s) => s.id === values.otherSourceId))
        noOtherSource.push(row.line);
    } else if (
      !choices.categories[values.type].some((c) => c.id === values.categoryId)
    ) {
      noCategory.push(row.line);
    }
  }
  const missing = [
    sourceGone && 'Choose another source to import into.',
    noCategory.length > 0 &&
      categoriesLoaded &&
      `Choose a category for the ${noCategory.length === 1 ? 'row on line' : 'rows on lines'} ${lineList(noCategory)}.`,
    noOtherSource.length > 0 &&
      `Choose the other source of the ${noOtherSource.length === 1 ? 'transfer on line' : 'transfers on lines'} ${lineList(noOtherSource)}.`,
  ].filter(Boolean);
  const blocked =
    sourceGone || noCategory.length > 0 || noOtherSource.length > 0;

  const bulkCategory = [
    ...choices.categories.expense,
    ...choices.categories.income,
  ].find((c) => c.id === bulk);
  const bulkIndexes = bulkCategory
    ? ticked
        .filter(
          ({ row, index }) =>
            rowValues(row, edits[index]).type === bulkCategory.kind,
        )
        .map(({ index }) => index)
    : [];

  return (
    <section aria-labelledby="review-heading">
      <fieldset disabled={sending} className="grid min-w-0 grid-cols-1 gap-4">
        <Card>
          <CardContent className="grid gap-4">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div>
                <StepHeading id="review-heading" focusOnMount={focusOnMount}>
                  3. Review
                </StepHeading>
                <p className="mt-1 text-sm text-muted-foreground">
                  {count(rows.length, 'row')} · {totals('new')} new ·{' '}
                  {totals('imported')} already imported ·{' '}
                  {count(totals('possibleDuplicate'), 'possible duplicate')} ·{' '}
                  {count(totals('error'), 'error')}
                </p>
              </div>
              <Button variant="outline" onClick={onEditColumns}>
                Edit columns
              </Button>
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <Field label="Show" htmlFor="review-filter">
                <NativeSelect
                  id="review-filter"
                  value={filter}
                  onChange={(e) => {
                    setFilter(e.target.value as Status | '');
                    setLimit(PAGE);
                  }}
                >
                  <option value="">All rows</option>
                  {STATUSES.map(({ status, label }) => (
                    <option key={status} value={status}>
                      {label} ({totals(status)})
                    </option>
                  ))}
                </NativeSelect>
              </Field>
              <Field label="Category for ticked rows" htmlFor="review-bulk">
                <div className="flex gap-2">
                  <NativeSelect
                    id="review-bulk"
                    className="min-w-0"
                    value={bulk}
                    onChange={(e) => setBulk(e.target.value)}
                  >
                    <option value="">Choose a category</option>
                    <optgroup label="Expenses">
                      {choices.categories.expense.map((c) => (
                        <option key={c.id} value={c.id}>
                          {c.name}
                        </option>
                      ))}
                    </optgroup>
                    <optgroup label="Incomes">
                      {choices.categories.income.map((c) => (
                        <option key={c.id} value={c.id}>
                          {c.name}
                        </option>
                      ))}
                    </optgroup>
                  </NativeSelect>
                  <Button
                    variant="outline"
                    disabled={bulkIndexes.length === 0}
                    onClick={() => {
                      onBulkCategory(bulkIndexes, bulk);
                      toast.success(
                        `${bulkCategory?.name} set on ${count(bulkIndexes.length, 'row')}`,
                      );
                    }}
                  >
                    {bulkCategory
                      ? `Apply to ${count(bulkIndexes.length, 'row')}`
                      : 'Apply'}
                  </Button>
                </div>
              </Field>
            </div>
          </CardContent>
        </Card>

        {visible.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            No rows with this status.
          </p>
        ) : (
          <ul
            ref={list}
            aria-label="Rows"
            // The margin keeps what has the focus above the sticky bar.
            className="grid grid-cols-1 gap-3 sm:gap-0 sm:divide-y sm:rounded-xl sm:border sm:bg-card [&_:is(li,input,select)]:scroll-mb-48"
          >
            {visible.slice(0, limit).map(({ row, index }) => (
              <ReviewRow
                key={index}
                row={row}
                index={index}
                ticked={isTicked(row, index, ticks)}
                edit={edits[index]}
                choices={choices}
                onTick={onTick}
                onEdit={onEdit}
              />
            ))}
          </ul>
        )}
        {visible.length > limit ? (
          <div className="flex items-center justify-center gap-3">
            <span className="text-sm text-muted-foreground">
              {limit} of {visible.length} rows shown
            </span>
            <Button
              variant="outline"
              className="scroll-mb-48"
              onClick={() => setLimit(limit + PAGE)}
            >
              Show more
            </Button>
          </div>
        ) : null}

        <div className="sticky bottom-0 grid gap-3 rounded-xl border bg-card p-4 shadow-lg">
          <div ref={refusal} tabIndex={-1} className="empty:hidden">
            <FormError message={error} />
          </div>
          <div className="flex flex-wrap items-center justify-end gap-3">
            <p role="status" className="text-sm text-muted-foreground">
              {missing.join(' ')}
            </p>
            <Button
              disabled={ticked.length === 0 || blocked}
              onClick={onImport}
            >
              {sending
                ? 'Importing…'
                : `Import ${count(ticked.length, 'transaction')}`}
            </Button>
          </div>
        </div>
      </fieldset>
    </section>
  );
}
