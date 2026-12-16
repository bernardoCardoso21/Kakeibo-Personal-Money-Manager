import type { Schemas } from '@kakeibo/api-client';
import {
  useDeleteRecurringRule,
  usePauseRecurringRule,
  useRecurringRules,
  useResumeRecurringRule,
  useUpcomingRecurring,
} from '@kakeibo/shared';
import { Pause, Pencil, Play, Plus, Trash2 } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import { errorMessage, FormError } from '@/components/form';
import { ConfirmDialog, EmptyState, PageHeader } from '@/components/page';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { shortDate, signedAmount } from '@/lib/amounts';
import { useLookups } from '@/lib/lookups';
import { cn } from '@/lib/utils';
import { RecurringDialog } from './RecurringDialog';
import { describeSchedule, isEnded } from '@kakeibo/shared';

type Rule = Schemas['RecurringRule'];

export function RecurringPage() {
  const rules = useRecurringRules();
  const upcoming = useUpcomingRecurring(30);
  const lookups = useLookups();
  const pause = usePauseRecurringRule();
  const resume = useResumeRecurringRule();
  const remove = useDeleteRecurringRule();
  const [editing, setEditing] = useState<Rule | 'new' | null>(null);
  const [deleting, setDeleting] = useState<Rule | null>(null);

  const titleOf = (r: { note?: string; categoryId: string }) =>
    r.note || lookups.category.get(r.categoryId)?.name || 'Recurring';

  async function run(action: () => Promise<unknown>, done: string) {
    try {
      await action();
      toast.success(done);
    } catch (error) {
      toast.error(errorMessage(error));
    }
  }

  return (
    <div>
      <PageHeader
        title="Recurring"
        description="Subscriptions, bills and salary, posted automatically."
        actions={
          <Button onClick={() => setEditing('new')}>
            <Plus /> New recurring
          </Button>
        }
      />

      <div className="grid gap-4 lg:grid-cols-[2fr_1fr]">
        <section>
          {rules.isError ? (
            <FormError message={errorMessage(rules.error)} />
          ) : rules.isPending ? (
            <p className="text-sm text-muted-foreground">Loading…</p>
          ) : rules.data.length === 0 ? (
            <EmptyState title="No recurring transactions yet">
              Add your rent, subscriptions or salary once and they post
              themselves.
            </EmptyState>
          ) : (
            <ul
              aria-label="Recurring rules"
              className="divide-y rounded-xl border bg-card"
            >
              {rules.data.map((r) => {
                const title = titleOf(r);
                const category = lookups.category.get(r.categoryId);
                const amount = signedAmount(r);
                const ended = isEnded(r);
                return (
                  <li
                    key={r.id}
                    className={cn(
                      'flex flex-wrap items-center gap-3 px-4 py-3',
                      (r.paused || ended) && 'opacity-70',
                    )}
                  >
                    <span
                      aria-hidden
                      className="size-3 shrink-0 rounded-full bg-muted-foreground/40"
                      style={
                        category
                          ? { backgroundColor: category.color }
                          : undefined
                      }
                    />
                    <div className="min-w-48 flex-1">
                      <p className="flex flex-wrap items-center gap-2 font-medium">
                        <span className="truncate">{title}</span>
                        {r.paused ? <Badge>Paused</Badge> : null}
                        {ended ? <Badge>Ended</Badge> : null}
                      </p>
                      <p className="text-xs text-muted-foreground">
                        {[
                          describeSchedule(r),
                          r.note ? category?.name : undefined,
                          lookups.source.get(r.sourceId)?.name,
                          !r.paused && !ended
                            ? `Next ${shortDate(r.nextRunDate)}`
                            : undefined,
                        ]
                          .filter(Boolean)
                          .join(' · ')}
                      </p>
                    </div>
                    <span
                      className={cn('tabular font-medium', amount.className)}
                    >
                      {amount.text}
                    </span>
                    <div className="ml-auto flex items-center">
                      {r.paused ? (
                        <Button
                          variant="ghost"
                          size="icon"
                          aria-label={`Resume ${title}`}
                          onClick={() =>
                            run(() => resume.mutateAsync(r.id), 'Resumed')
                          }
                        >
                          <Play />
                        </Button>
                      ) : (
                        <Button
                          variant="ghost"
                          size="icon"
                          aria-label={`Pause ${title}`}
                          onClick={() =>
                            run(() => pause.mutateAsync(r.id), 'Paused')
                          }
                        >
                          <Pause />
                        </Button>
                      )}
                      <Button
                        variant="ghost"
                        size="icon"
                        aria-label={`Edit ${title}`}
                        onClick={() => setEditing(r)}
                      >
                        <Pencil />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        aria-label={`Delete ${title}`}
                        onClick={() => setDeleting(r)}
                      >
                        <Trash2 />
                      </Button>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </section>

        <Card className="self-start">
          <CardHeader>
            <CardTitle id="upcoming-30">Upcoming (next 30 days)</CardTitle>
          </CardHeader>
          <CardContent className="pt-2">
            {(upcoming.data ?? []).length === 0 ? (
              <p className="text-sm text-muted-foreground">
                Nothing due in the next 30 days.
              </p>
            ) : (
              <ul aria-labelledby="upcoming-30" className="divide-y">
                {(upcoming.data ?? []).map((o) => {
                  const amount = signedAmount(o);
                  return (
                    <li
                      key={`${o.ruleId}-${o.date}`}
                      className="flex items-center justify-between gap-3 py-2 text-sm"
                    >
                      <span className="min-w-0">
                        <span className="block truncate font-medium">
                          {titleOf(o)}
                        </span>
                        <span className="text-xs text-muted-foreground">
                          {shortDate(o.date)}
                        </span>
                      </span>
                      <span className={cn('tabular', amount.className)}>
                        {amount.text}
                      </span>
                    </li>
                  );
                })}
              </ul>
            )}
          </CardContent>
        </Card>
      </div>

      {editing ? (
        <RecurringDialog
          open
          onOpenChange={(open) => !open && setEditing(null)}
          rule={editing === 'new' ? undefined : editing}
        />
      ) : null}
      <ConfirmDialog
        open={!!deleting}
        onOpenChange={(open) => !open && setDeleting(null)}
        title="Delete recurring transaction?"
        description="Future occurrences stop. Transactions already posted stay in your history."
        confirmLabel="Delete"
        onConfirm={() =>
          deleting
            ? run(() => remove.mutateAsync(deleting.id), 'Recurring deleted')
            : undefined
        }
      />
    </div>
  );
}
