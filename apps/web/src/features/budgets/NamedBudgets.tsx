import type { Schemas } from '@kakeibo/api-client';
import {
  useCategories,
  useDeleteNamedBudget,
  useNamedBudgets,
  useUpdateNamedBudget,
} from '@kakeibo/shared';
import { useState } from 'react';
import { toast } from 'sonner';
import { errorMessage, FormError } from '@/components/form';
import { ConfirmDialog, EmptyState } from '@/components/page';
import { NamedBudgetCard } from './NamedBudgetCard';
import { NamedBudgetDialog } from './NamedBudgetDialog';

type NamedBudget = Schemas['NamedBudget'];

export function NamedBudgets({
  creating,
  onCreatingChange,
}: {
  creating: boolean;
  onCreatingChange: (open: boolean) => void;
}) {
  const [showArchived, setShowArchived] = useState(false);
  const budgets = useNamedBudgets({ includeArchived: showArchived });
  const categories = useCategories({ kind: 'expense', includeArchived: true });
  const update = useUpdateNamedBudget();
  const remove = useDeleteNamedBudget();
  const [editing, setEditing] = useState<NamedBudget | null>(null);
  const [deleting, setDeleting] = useState<NamedBudget | null>(null);

  async function run(action: () => Promise<unknown>, done: string) {
    try {
      await action();
      toast.success(done);
    } catch (error) {
      toast.error(errorMessage(error));
    }
  }

  return (
    <section aria-labelledby="named-budgets-heading">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <h2 id="named-budgets-heading" className="text-lg font-semibold">
          Named budgets
        </h2>
        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            checked={showArchived}
            onChange={(e) => setShowArchived(e.target.checked)}
          />
          Show archived
        </label>
      </div>

      {budgets.isError ? (
        <FormError message={errorMessage(budgets.error)} />
      ) : budgets.isPending ? (
        <p className="text-sm text-muted-foreground">Loading…</p>
      ) : budgets.data.length === 0 ? (
        <EmptyState title="No named budgets yet">
          Create one for groceries, a hobby or a yearly trip
          {showArchived
            ? '.'
            : ', or turn on “Show archived” to see any archived ones.'}
        </EmptyState>
      ) : (
        <div className="grid gap-4 lg:grid-cols-2">
          {budgets.data.map((budget) => (
            <NamedBudgetCard
              key={budget.id}
              budget={budget}
              categories={categories.data ?? []}
              onEdit={() => setEditing(budget)}
              onArchive={() =>
                run(
                  () =>
                    update.mutateAsync({
                      id: budget.id,
                      archived: !budget.archivedAt,
                    }),
                  budget.archivedAt ? 'Budget restored' : 'Budget archived',
                )
              }
              onDelete={() => setDeleting(budget)}
              onGone={budgets.refetch}
            />
          ))}
        </div>
      )}

      {creating ? (
        <NamedBudgetDialog open onOpenChange={onCreatingChange} />
      ) : null}
      {editing ? (
        <NamedBudgetDialog
          open
          onOpenChange={(open) => !open && setEditing(null)}
          budget={editing}
        />
      ) : null}
      <ConfirmDialog
        open={!!deleting}
        onOpenChange={(open) => !open && setDeleting(null)}
        title="Delete budget?"
        description="Only the budget is removed. Your transactions stay."
        confirmLabel="Delete"
        onConfirm={() =>
          deleting
            ? run(() => remove.mutateAsync(deleting.id), 'Budget deleted')
            : undefined
        }
      />
    </section>
  );
}
