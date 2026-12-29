import type { Schemas } from '@kakeibo/api-client';
import {
  useCategories,
  useDeleteNamedBudget,
  useNamedBudgets,
  useUpdateNamedBudget,
} from '@kakeibo/shared';
import { useRef, useState } from 'react';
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
  const heading = useRef<HTMLHeadingElement>(null);
  const deleted = useRef(false);

  async function run(action: () => Promise<unknown>, done: string) {
    try {
      await action();
      toast.success(done);
      return true;
    } catch (error) {
      toast.error(errorMessage(error));
      return false;
    }
  }

  async function toggleArchived({ id, archivedAt }: NamedBudget) {
    const saved = await run(
      () => update.mutateAsync({ id, archived: !archivedAt }),
      archivedAt ? 'Budget restored' : 'Budget archived',
    );
    // The card goes away with the button that had focus.
    if (saved && !archivedAt && !showArchived) heading.current?.focus();
  }

  return (
    <section aria-labelledby="named-budgets-heading">
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <h2
          ref={heading}
          id="named-budgets-heading"
          tabIndex={-1}
          className="text-lg font-semibold"
        >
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
              onArchive={() => toggleArchived(budget)}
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
        onConfirm={async () => {
          if (!deleting) return;
          deleted.current = await run(
            () => remove.mutateAsync(deleting.id),
            'Budget deleted',
          );
        }}
        onCloseAutoFocus={(event) => {
          if (!deleted.current) return;
          deleted.current = false;
          event.preventDefault();
          heading.current?.focus();
        }}
      />
    </section>
  );
}
