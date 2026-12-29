import type { Schemas } from '@kakeibo/api-client';
import {
  addDays,
  ApiError,
  budgetPeriodLabel,
  budgetRepeatLabel,
  formatMoney,
  useNamedBudget,
} from '@kakeibo/shared';
import {
  Archive,
  ArchiveRestore,
  ChevronLeft,
  ChevronRight,
  Pencil,
  Trash2,
} from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { errorMessage, FormError } from '@/components/form';
import { Meter } from '@/components/Meter';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { StatusLabel } from '@/features/dashboard/IncomeBar';
import { cn } from '@/lib/utils';

type NamedBudget = Schemas['NamedBudget'];

function statusText({ status, remaining }: NamedBudget): string | undefined {
  if (status !== 'over') return undefined;
  return remaining.amountCents < 0 ? 'Over budget' : 'All spent';
}

function BudgetPeriod({
  budget,
  onGone,
}: {
  budget: NamedBudget;
  onGone: () => void;
}) {
  const [page, setPage] = useState<{ date: string; from: NamedBudget }>();
  const viewed = useNamedBudget(budget.id, page?.date);
  const previousButton = useRef<HTMLButtonElement>(null);
  // A 404 means the budget was deleted elsewhere, so the card goes once the list is refreshed.
  const gone = viewed.error instanceof ApiError && viewed.error.status === 404;
  useEffect(() => {
    if (gone) onGone();
  }, [gone, onGone]);

  const failed = !!page && viewed.isError && !gone;
  const shown = page ? (viewed.data ?? page.from) : budget;

  function open(date: string) {
    if (failed && date === page.date) void viewed.refetch();
    else setPage({ date, from: shown });
  }

  return (
    <>
      <div className="flex items-center justify-between gap-1">
        <Button
          ref={previousButton}
          variant="outline"
          size="icon"
          aria-label={`Previous period of ${budget.name}`}
          onClick={() => open(addDays(shown.from, -1))}
        >
          <ChevronLeft />
        </Button>
        <span className="text-center text-sm font-medium" aria-live="polite">
          {budgetPeriodLabel(shown.period, shown.from, shown.to)}
        </span>
        <Button
          variant="outline"
          size="icon"
          aria-label={`Next period of ${budget.name}`}
          onClick={() => open(addDays(shown.to, 1))}
        >
          <ChevronRight />
        </Button>
      </div>
      {failed ? (
        <div className="grid justify-items-start gap-3">
          <FormError message={errorMessage(viewed.error)} />
          <Button
            size="sm"
            variant="outline"
            onClick={() => {
              setPage(undefined);
              previousButton.current?.focus();
            }}
          >
            Back to current period
          </Button>
        </div>
      ) : (
        <PeriodFigures name={budget.name} shown={shown} />
      )}
    </>
  );
}

function PeriodFigures({ name, shown }: { name: string; shown: NamedBudget }) {
  const remainingCents = shown.remaining.amountCents;
  return (
    <>
      <p className="flex flex-wrap items-baseline justify-between gap-x-2 text-sm text-muted-foreground">
        <span>
          <span className="text-xl font-semibold text-foreground">
            {formatMoney(shown.spent)}
          </span>{' '}
          of {formatMoney(shown.amount)}
        </span>
        <span>{Math.round(shown.percent)}%</span>
      </p>
      <Meter
        percent={shown.percent}
        status={shown.status}
        label={`${name} used`}
      />
      <div className="flex flex-wrap items-center justify-between gap-2 text-sm">
        <span className={cn(remainingCents < 0 && 'text-destructive')}>
          {remainingCents < 0
            ? `over by ${formatMoney(-remainingCents)}`
            : `${formatMoney(remainingCents)} left`}
        </span>
        <StatusLabel status={shown.status} text={statusText(shown)} />
      </div>
    </>
  );
}

export function NamedBudgetCard({
  budget,
  categories,
  onEdit,
  onArchive,
  onDelete,
  onGone,
}: {
  budget: NamedBudget;
  categories: Schemas['Category'][];
  onEdit: () => void;
  onArchive: () => void;
  onDelete: () => void;
  onGone: () => void;
}) {
  const archived = !!budget.archivedAt;
  const headingId = `named-budget-${budget.id}`;
  const categoryNames = categories
    .filter((c) => budget.categoryIds.includes(c.id))
    .map((c) => c.name)
    .join(', ');
  const periodKey = [
    budget.period,
    budget.intervalWeeks,
    budget.startWeek,
  ].join();

  return (
    <Card className={cn('min-w-0', archived && 'bg-muted/50')}>
      <article aria-labelledby={headingId}>
        <CardContent className="grid gap-3">
          <div className="flex items-start justify-between gap-2">
            <div className="min-w-0">
              <h3 id={headingId} className="font-semibold wrap-anywhere">
                {budget.name}
              </h3>
              <p className="text-sm wrap-anywhere text-muted-foreground">
                {budgetRepeatLabel(budget.period, budget.intervalWeeks)}
                {categoryNames ? ` · ${categoryNames}` : ''}
              </p>
              {archived ? <Badge className="mt-1">Archived</Badge> : null}
            </div>
            <div className="flex shrink-0">
              {archived ? null : (
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label={`Edit ${budget.name}`}
                  onClick={onEdit}
                >
                  <Pencil />
                </Button>
              )}
              <Button
                variant="ghost"
                size="icon"
                aria-label={`${archived ? 'Restore' : 'Archive'} ${budget.name}`}
                onClick={onArchive}
              >
                {archived ? <ArchiveRestore /> : <Archive />}
              </Button>
              {archived ? (
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label={`Delete ${budget.name}`}
                  onClick={onDelete}
                >
                  <Trash2 />
                </Button>
              ) : null}
            </div>
          </div>
          <BudgetPeriod key={periodKey} budget={budget} onGone={onGone} />
        </CardContent>
      </article>
    </Card>
  );
}
