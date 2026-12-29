import type { Schemas } from '@kakeibo/api-client';
import {
  formatMoney,
  useDashboard,
  useDeleteGoal,
  useGoals,
  useUpdateGoal,
} from '@kakeibo/shared';
import {
  Archive,
  ArchiveRestore,
  Minus,
  Pencil,
  Plus,
  Trash2,
} from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import { errorMessage, FormError } from '@/components/form';
import { Meter } from '@/components/Meter';
import { ConfirmDialog, EmptyState, PageHeader } from '@/components/page';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { longDate } from '@/lib/amounts';
import { cn } from '@/lib/utils';
import { ContributionDialog } from './ContributionDialog';
import { GoalDialog } from './GoalDialog';

type Goal = Schemas['Goal'];

function GoalCard({
  goal,
  onContribute,
  onWithdraw,
  onEdit,
  onArchive,
  onDelete,
}: {
  goal: Goal;
  onContribute: () => void;
  onWithdraw: () => void;
  onEdit: () => void;
  onArchive: () => void;
  onDelete: () => void;
}) {
  const archived = !!goal.archivedAt;
  const reached = goal.remaining.amountCents <= 0;
  const headingId = `goal-${goal.id}`;
  return (
    <Card className={cn(archived && 'opacity-75')}>
      <article aria-labelledby={headingId}>
        <CardContent className="grid gap-3">
          <div className="flex items-start justify-between gap-2">
            <h2
              id={headingId}
              className="flex items-center gap-2 font-semibold"
            >
              <span
                aria-hidden
                className="size-3 rounded-full"
                style={{ backgroundColor: goal.color }}
              />
              {goal.name}
            </h2>
            <div className="flex gap-1">
              {reached ? <Badge>Reached</Badge> : null}
              {archived ? <Badge>Archived</Badge> : null}
            </div>
          </div>
          <p className="text-sm text-muted-foreground">
            <span className="text-xl font-semibold text-foreground">
              {formatMoney(goal.saved)}
            </span>{' '}
            of {formatMoney(goal.target)}
          </p>
          <Meter percent={goal.percent} label={`${goal.name} progress`} />
          <p className="flex justify-between text-sm">
            <span>{Math.floor(goal.percent)}%</span>
            <span className="text-muted-foreground">
              {reached ? 'Done' : `${formatMoney(goal.remaining)} to go`}
            </span>
          </p>
          {goal.deadline ? (
            <p className="text-xs text-muted-foreground">
              By {longDate(goal.deadline)}
              {goal.requiredPerMonth && !reached
                ? ` · ${formatMoney(goal.requiredPerMonth)} a month`
                : ''}
            </p>
          ) : null}
          <div className="flex flex-wrap items-center gap-1 pt-1">
            {!archived ? (
              <Button size="sm" onClick={onContribute}>
                <Plus /> Add money
              </Button>
            ) : null}
            <Button
              size="sm"
              variant="outline"
              onClick={onWithdraw}
              disabled={goal.saved.amountCents <= 0}
            >
              <Minus /> Withdraw
            </Button>
            <div className="ml-auto flex">
              <Button
                variant="ghost"
                size="icon"
                aria-label={`Edit ${goal.name}`}
                onClick={onEdit}
              >
                <Pencil />
              </Button>
              <Button
                variant="ghost"
                size="icon"
                aria-label={`${archived ? 'Restore' : 'Archive'} ${goal.name}`}
                onClick={onArchive}
              >
                {archived ? <ArchiveRestore /> : <Archive />}
              </Button>
              <Button
                variant="ghost"
                size="icon"
                aria-label={`Delete ${goal.name}`}
                onClick={onDelete}
              >
                <Trash2 />
              </Button>
            </div>
          </div>
        </CardContent>
      </article>
    </Card>
  );
}

export function GoalsPage() {
  const [showArchived, setShowArchived] = useState(false);
  const goals = useGoals({ includeArchived: showArchived });
  const dashboard = useDashboard();
  const update = useUpdateGoal();
  const remove = useDeleteGoal();
  const [editing, setEditing] = useState<Goal | 'new' | null>(null);
  const [moving, setMoving] = useState<{
    goal: Goal;
    direction: 'contribute' | 'withdraw';
  } | null>(null);
  const [deleting, setDeleting] = useState<Goal | null>(null);

  async function run(action: () => Promise<unknown>, done: string) {
    try {
      await action();
      toast.success(done);
    } catch (error) {
      toast.error(errorMessage(error));
    }
  }

  const d = dashboard.data;

  return (
    <div>
      <PageHeader
        title="Goals"
        description="Earmark money for what you're saving towards."
        actions={
          <Button onClick={() => setEditing('new')}>
            <Plus /> New goal
          </Button>
        }
      />

      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        {d ? (
          <p className="text-sm text-muted-foreground">
            Allocated{' '}
            <span
              data-testid="goals-allocated"
              className="font-medium text-foreground"
            >
              {formatMoney(d.allocatedToGoals)}
            </span>{' '}
            {d.taxReserve ? (
              <>
                · Reserved for tax{' '}
                <span
                  data-testid="goals-tax-reserve"
                  className="font-medium text-foreground"
                >
                  {formatMoney(d.taxReserve)}
                </span>{' '}
              </>
            ) : null}
            · Free{' '}
            <span
              data-testid="goals-free"
              className={cn(
                'font-medium text-foreground',
                d.freeMoney.amountCents < 0 && 'text-destructive',
              )}
            >
              {formatMoney(d.freeMoney)}
            </span>
          </p>
        ) : (
          <span />
        )}
        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            checked={showArchived}
            onChange={(e) => setShowArchived(e.target.checked)}
          />
          Show archived
        </label>
      </div>

      {goals.isError ? (
        <FormError message={errorMessage(goals.error)} />
      ) : goals.isPending ? (
        <p className="text-sm text-muted-foreground">Loading…</p>
      ) : goals.data.length === 0 ? (
        <EmptyState title="No goals yet">
          Create one for a trip, a move or a safety net.
        </EmptyState>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {goals.data.map((goal) => (
            <GoalCard
              key={goal.id}
              goal={goal}
              onContribute={() => setMoving({ goal, direction: 'contribute' })}
              onWithdraw={() => setMoving({ goal, direction: 'withdraw' })}
              onEdit={() => setEditing(goal)}
              onArchive={() =>
                run(
                  () =>
                    update.mutateAsync({
                      id: goal.id,
                      archived: !goal.archivedAt,
                    }),
                  goal.archivedAt ? 'Goal restored' : 'Goal archived',
                )
              }
              onDelete={() => setDeleting(goal)}
            />
          ))}
        </div>
      )}

      {editing ? (
        <GoalDialog
          open
          onOpenChange={(open) => !open && setEditing(null)}
          goal={editing === 'new' ? undefined : editing}
        />
      ) : null}
      {moving ? (
        <ContributionDialog
          open
          onOpenChange={(open) => !open && setMoving(null)}
          goal={moving.goal}
          direction={moving.direction}
        />
      ) : null}
      <ConfirmDialog
        open={!!deleting}
        onOpenChange={(open) => !open && setDeleting(null)}
        title="Delete goal?"
        description="The goal and its contributions are removed, so its money counts as free again."
        confirmLabel="Delete"
        onConfirm={() =>
          deleting
            ? run(() => remove.mutateAsync(deleting.id), 'Goal deleted')
            : undefined
        }
      />
    </div>
  );
}
