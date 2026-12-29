import { todayLocal, useImports, useSources } from '@kakeibo/shared';
import { useRef, useState } from 'react';
import { errorMessage, FormError } from '@/components/form';
import { Button } from '@/components/ui/button';
import { longDate } from '@/lib/amounts';
import { count } from './importRows';
import { UndoImportDialog, type UndoTarget } from './UndoImportDialog';

export function PastImports() {
  const imports = useImports();
  const sources = useSources({ includeArchived: true });
  const [undoing, setUndoing] = useState<UndoTarget | null>(null);
  const heading = useRef<HTMLHeadingElement>(null);

  return (
    <section aria-labelledby="past-imports-heading" className="mt-8">
      <h2
        ref={heading}
        id="past-imports-heading"
        tabIndex={-1}
        className="mb-4 text-lg font-semibold"
      >
        Past imports
      </h2>
      {imports.isError ? (
        <FormError message={errorMessage(imports.error)} />
      ) : imports.isPending ? (
        <p className="text-sm text-muted-foreground">Loading…</p>
      ) : imports.data.length === 0 ? (
        <p className="text-sm text-muted-foreground">No imports yet.</p>
      ) : (
        <ul className="divide-y rounded-xl border bg-card">
          {imports.data.map((item) => {
            const date = longDate(todayLocal(new Date(item.createdAt)));
            const source = sources.data?.find((s) => s.id === item.sourceId);
            return (
              <li
                key={item.id}
                className="flex items-center justify-between gap-3 px-4 py-3"
              >
                <div className="min-w-0">
                  <p className="font-medium break-words">{item.fileName}</p>
                  <p className="text-xs text-muted-foreground">
                    {source ? `${source.name} · ` : ''}
                    {date} · {count(item.transactionCount, 'transaction')}
                  </p>
                </div>
                <Button
                  variant="outline"
                  size="sm"
                  aria-label={`Undo import of ${item.fileName}, ${date}`}
                  onClick={() => setUndoing(item)}
                >
                  Undo
                </Button>
              </li>
            );
          })}
        </ul>
      )}
      <UndoImportDialog
        target={undoing}
        onClose={() => setUndoing(null)}
        headingRef={heading}
      />
    </section>
  );
}
