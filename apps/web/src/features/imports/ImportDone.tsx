import type { Schemas } from '@kakeibo/api-client';
import { formatMoney, useSources } from '@kakeibo/shared';
import { useRef, useState } from 'react';
import { errorMessage } from '@/components/form';
import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';
import { AdjustDialog } from '@/features/sources/AdjustDialog';
import { count } from './importRows';
import { RetryError } from './RetryError';
import { StepHeading } from './StepHeading';
import { UndoImportDialog, type UndoTarget } from './UndoImportDialog';

export function ImportDone({
  result: { importId, imported, skipped },
  fileName,
  sourceId,
  onRestart,
}: {
  result: Schemas['ImportResult'];
  fileName: string;
  sourceId: string;
  onRestart: () => void;
}) {
  const sources = useSources();
  const source = sources.data?.find((s) => s.id === sourceId);
  const [undoing, setUndoing] = useState<UndoTarget | null>(null);
  const [undone, setUndone] = useState(false);
  const [reconciling, setReconciling] = useState(false);
  const heading = useRef<HTMLHeadingElement>(null);

  return (
    <section aria-labelledby="done-heading">
      <Card>
        <CardContent className="grid gap-4">
          <StepHeading id="done-heading" ref={heading}>
            4. Done
          </StepHeading>
          <p>
            {undone ? (
              'The import was undone.'
            ) : (
              <>
                {count(imported, 'transaction')} imported from {fileName}.
                {skipped > 0
                  ? ` ${count(skipped, 'row was', 'rows were')} already imported.`
                  : ''}
              </>
            )}
          </p>
          {sources.isError ? (
            <RetryError
              message={errorMessage(sources.error)}
              onRetry={() => void sources.refetch()}
            />
          ) : source ? (
            <p className="text-sm text-muted-foreground">
              {source.name} now has a balance of{' '}
              <span className="tabular">{formatMoney(source.balance)}</span>. If
              your bank shows another amount, reconcile it.
            </p>
          ) : null}
          <div className="flex flex-wrap gap-2">
            <Button onClick={onRestart}>Import another file</Button>
            <Button
              variant="outline"
              disabled={!source || sources.isFetching}
              onClick={() => setReconciling(true)}
            >
              Reconcile balance
            </Button>
            {importId && !undone ? (
              <Button
                variant="outline"
                onClick={() =>
                  setUndoing({
                    id: importId,
                    fileName,
                    transactionCount: imported,
                  })
                }
              >
                Undo import
              </Button>
            ) : null}
          </div>
        </CardContent>
      </Card>
      <UndoImportDialog
        target={undoing}
        onClose={() => setUndoing(null)}
        onUndone={() => setUndone(true)}
        headingRef={heading}
      />
      {source ? (
        <AdjustDialog
          open={reconciling}
          onOpenChange={setReconciling}
          source={source}
        />
      ) : null}
    </section>
  );
}
