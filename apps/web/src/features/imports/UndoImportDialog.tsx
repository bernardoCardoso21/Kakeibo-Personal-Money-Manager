import { useUndoImport } from '@kakeibo/shared';
import { useRef, useState, type RefObject } from 'react';
import { toast } from 'sonner';
import { errorMessage } from '@/components/form';
import { ConfirmDialog } from '@/components/page';
import { count } from './importRows';

export interface UndoTarget {
  id: string;
  fileName: string;
  transactionCount: number;
}

export function UndoImportDialog({
  target,
  onClose,
  onUndone,
  headingRef,
}: {
  target: UndoTarget | null;
  onClose: () => void;
  onUndone?: () => void;
  headingRef: RefObject<HTMLHeadingElement | null>;
}) {
  const undo = useUndoImport();
  const [pending, setPending] = useState(false);
  const undone = useRef(false);

  async function confirm() {
    if (!target) return;
    setPending(true);
    try {
      await undo.mutateAsync(target.id);
      undone.current = true;
      toast.success('Import undone');
      onUndone?.();
    } catch (error) {
      undone.current = false;
      toast.error(errorMessage(error));
    } finally {
      setPending(false);
    }
  }

  return (
    <ConfirmDialog
      open={!!target}
      onOpenChange={(open) => !open && !pending && onClose()}
      title="Undo import?"
      description={
        target
          ? `This deletes the ${count(target.transactionCount, 'transaction')} imported from ${target.fileName}, including any you have edited since.`
          : ''
      }
      confirmLabel="Undo import"
      pending={pending}
      onConfirm={confirm}
      onCloseAutoFocus={(event) => {
        // The button that opened the dialog goes away with the import.
        if (!undone.current) return;
        undone.current = false;
        event.preventDefault();
        headingRef.current?.focus();
      }}
    />
  );
}
