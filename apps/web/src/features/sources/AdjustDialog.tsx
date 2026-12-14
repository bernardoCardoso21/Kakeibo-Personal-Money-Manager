import { zodResolver } from '@hookform/resolvers/zod';
import type { Schemas } from '@kakeibo/api-client';
import {
  adjustFormSchema,
  formatMoney,
  money,
  parseSignedAmountToCents,
  useAdjustSource,
  type AdjustFormInput,
  type AdjustFormValues,
} from '@kakeibo/shared';
import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { toast } from 'sonner';
import { errorMessage, FormActions, FormError } from '@/components/form';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from '@/components/ui/dialog';
import { Field } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

export function AdjustDialog({
  open,
  onOpenChange,
  source,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  source: Schemas['Source'];
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogTitle>Reconcile {source.name}</DialogTitle>
        <DialogDescription>
          Enter the balance your bank shows. Kakeibo records the difference as
          an adjustment, not as income or an expense.
        </DialogDescription>
        <AdjustForm source={source} onDone={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  );
}

function AdjustForm({
  source,
  onDone,
}: {
  source: Schemas['Source'];
  onDone: () => void;
}) {
  const adjust = useAdjustSource();
  const [formError, setFormError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    watch,
    formState: { errors, isSubmitting },
  } = useForm<AdjustFormInput, unknown, AdjustFormValues>({
    resolver: zodResolver(adjustFormSchema),
    defaultValues: { actualBalance: '' },
  });

  const typed = parseSignedAmountToCents(watch('actualBalance') ?? '');
  const delta = typed === null ? null : typed - source.balance.amountCents;

  const submit = handleSubmit(async (values) => {
    setFormError(null);
    try {
      await adjust.mutateAsync({
        id: source.id,
        actualBalance: money(values.actualBalanceCents),
      });
      toast.success('Balance reconciled');
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  });

  return (
    <form onSubmit={submit} noValidate className="grid gap-4">
      <p className="text-sm">
        Current balance:{' '}
        <strong className="tabular">{formatMoney(source.balance)}</strong>
      </p>
      <Field
        label="Actual balance"
        htmlFor="adjust-balance"
        error={errors.actualBalance?.message}
      >
        <Input
          id="adjust-balance"
          inputMode="decimal"
          autoComplete="off"
          placeholder="0,00"
          aria-invalid={!!errors.actualBalance}
          {...register('actualBalance')}
        />
      </Field>
      {delta !== null ? (
        <p className="text-sm text-muted-foreground">
          Difference: <span className="tabular">{formatMoney(delta)}</span>
        </p>
      ) : null}
      <FormError message={formError} />
      <FormActions>
        <Button variant="ghost" onClick={onDone}>
          Cancel
        </Button>
        <Button type="submit" disabled={isSubmitting}>
          Reconcile
        </Button>
      </FormActions>
    </form>
  );
}
