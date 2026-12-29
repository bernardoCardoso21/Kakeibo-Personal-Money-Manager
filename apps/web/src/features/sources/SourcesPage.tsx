import type { Schemas } from '@kakeibo/api-client';
import {
  formatMoney,
  useArchiveSource,
  useDeleteSource,
  useSources,
  useUnarchiveSource,
} from '@kakeibo/shared';
import {
  Archive,
  ArchiveRestore,
  Ellipsis,
  Pencil,
  Plus,
  Scale,
  Trash2,
} from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import { errorMessage, FormError } from '@/components/form';
import { ConfirmDialog, EmptyState, PageHeader } from '@/components/page';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Card, CardContent } from '@/components/ui/card';
import { AdjustDialog } from './AdjustDialog';
import { SOURCE_KINDS, SourceDialog } from './SourceDialog';

type Source = Schemas['Source'];

export function SourcesPage() {
  const [showArchived, setShowArchived] = useState(false);
  const sources = useSources({ includeArchived: showArchived });
  const archive = useArchiveSource();
  const unarchive = useUnarchiveSource();
  const remove = useDeleteSource();
  const [editing, setEditing] = useState<Source | 'new' | null>(null);
  const [reconciling, setReconciling] = useState<Source | null>(null);
  const [deleting, setDeleting] = useState<Source | null>(null);

  const items = sources.data ?? [];
  const netWorth = items
    .filter((s) => !s.archivedAt)
    .reduce((sum, s) => sum + s.balance.amountCents, 0);

  async function run(action: () => Promise<unknown>, success: string) {
    try {
      await action();
      toast.success(success);
    } catch (error) {
      toast.error(errorMessage(error));
    }
  }

  return (
    <>
      <PageHeader
        title="Sources"
        description={
          sources.isSuccess
            ? `Net worth ${formatMoney(netWorth)} across ${items.filter((s) => !s.archivedAt).length} sources`
            : undefined
        }
        actions={
          <>
            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={showArchived}
                onChange={(e) => setShowArchived(e.target.checked)}
              />
              Show archived
            </label>
            <Button onClick={() => setEditing('new')}>
              <Plus /> Add source
            </Button>
          </>
        }
      />
      {sources.isError ? (
        <FormError message={errorMessage(sources.error)} />
      ) : null}
      {sources.isSuccess && items.length === 0 ? (
        <EmptyState title="No sources yet">
          Add your first bank account, wallet or marketplace.
        </EmptyState>
      ) : null}
      <ul className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        {items.map((source) => (
          <li key={source.id}>
            <Card className={source.archivedAt ? 'opacity-70' : undefined}>
              <CardContent className="grid grid-cols-1 gap-4">
                <div className="flex items-start justify-between gap-3">
                  <div className="flex min-w-0 items-center gap-3">
                    <span
                      aria-hidden
                      className="size-3 shrink-0 rounded-full"
                      style={{ backgroundColor: source.color }}
                    />
                    <div className="min-w-0">
                      <h2 className="truncate font-medium">{source.name}</h2>
                      <p className="text-xs text-muted-foreground">
                        {
                          SOURCE_KINDS.find((k) => k.value === source.kind)
                            ?.label
                        }
                      </p>
                    </div>
                  </div>
                  {source.archivedAt ? <Badge>Archived</Badge> : null}
                </div>
                <p
                  className="tabular text-2xl font-semibold"
                  aria-label={`${source.name} balance`}
                >
                  {formatMoney(source.balance)}
                </p>
                <div className="-mx-2 flex flex-wrap gap-1">
                  {source.archivedAt ? (
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() =>
                        run(
                          () => unarchive.mutateAsync(source.id),
                          'Source restored',
                        )
                      }
                    >
                      <ArchiveRestore /> Restore
                    </Button>
                  ) : (
                    <>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => setEditing(source)}
                      >
                        <Pencil /> Edit
                      </Button>
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => setReconciling(source)}
                      >
                        <Scale /> Reconcile
                      </Button>
                    </>
                  )}
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                      <Button
                        variant="ghost"
                        size="sm"
                        className="ml-auto"
                        aria-label={`More actions for ${source.name}`}
                      >
                        <Ellipsis />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent>
                      {source.archivedAt ? null : (
                        <DropdownMenuItem
                          onSelect={() =>
                            run(
                              () => archive.mutateAsync(source.id),
                              'Source archived',
                            )
                          }
                        >
                          <Archive /> Archive
                        </DropdownMenuItem>
                      )}
                      <DropdownMenuItem
                        className="text-destructive data-highlighted:text-destructive"
                        onSelect={() => setDeleting(source)}
                      >
                        <Trash2 /> Delete
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>
              </CardContent>
            </Card>
          </li>
        ))}
      </ul>

      {editing ? (
        <SourceDialog
          open
          onOpenChange={(open) => !open && setEditing(null)}
          source={editing === 'new' ? undefined : editing}
        />
      ) : null}
      {reconciling ? (
        <AdjustDialog
          open
          onOpenChange={(open) => !open && setReconciling(null)}
          source={reconciling}
        />
      ) : null}
      {deleting ? (
        <ConfirmDialog
          open
          onOpenChange={(open) => !open && setDeleting(null)}
          title={`Delete ${deleting.name}?`}
          description="Sources with transactions can't be deleted; archive them instead."
          confirmLabel="Delete"
          onConfirm={() =>
            run(() => remove.mutateAsync(deleting.id), 'Source deleted')
          }
        />
      ) : null}
    </>
  );
}
