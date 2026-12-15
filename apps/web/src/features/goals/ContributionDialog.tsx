import { zodResolver } from '@hookform/resolvers/zod';
import type { Schemas } from '@kakeibo/api-client';
import {
  contributionFormSchema,
  formatMoney,
  money,
  todayLocal,
  useCreateContribution,
  type ContributionFormInput,
  type ContributionFormValues,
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

type Direction = ContributionFormInput['direction'];

export function ContributionDialog({
  open,
  onOpenChange,
  goal,
  direction = 'contribute',
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  goal: Schemas['Goal'];
  direction?: Direction;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogTitle>{goal.name}</DialogTitle>
        <DialogDescription>
          {formatMoney(goal.saved)} saved of {formatMoney(goal.target)}.
        </DialogDescription>
        <ContributionForm
          goal={goal}
          direction={goal.archivedAt ? 'withdraw' : direction}
          onDone={() => onOpenChange(false)}
        />
      </DialogContent>
    </Dialog>
  );
}

function ContributionForm({
  goal,
  direction,
  onDone,
}: {
  goal: Schemas['Goal'];
  direction: Direction;
  onDone: () => void;
}) {
  const create = useCreateContribution();
  const [formError, setFormError] = useState<string | null>(null);
  const archived = !!goal.archivedAt;
  const {
    register,
    handleSubmit,
    setError,
    formState: { errors, isSubmitting },
  } = useForm<ContributionFormInput, unknown, ContributionFormValues>({
    resolver: zodResolver(contributionFormSchema),
    defaultValues: { direction, amount: '', date: todayLocal(), note: '' },
  });

  const submit = handleSubmit(async (v) => {
    setFormError(null);
    if (-v.amountCents > goal.saved.amountCents) {
      setError('amount', {
        message: `You can withdraw at most ${formatMoney(goal.saved)}`,
      });
      return;
    }
    try {
      await create.mutateAsync({
        goalId: goal.id,
        amount: money(v.amountCents),
        date: v.date,
        ...(v.note ? { note: v.note } : {}),
      });
      toast.success(v.amountCents > 0 ? 'Money added' : 'Money withdrawn');
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  });

  return (
    <form onSubmit={submit} noValidate className="grid gap-4">
      <fieldset className="flex gap-4">
        <legend className="sr-only">Direction</legend>
        <label className="flex items-center gap-2 text-sm">
          <input
            type="radio"
            value="contribute"
            disabled={archived}
            {...register('direction')}
          />
          Add money
        </label>
        <label className="flex items-center gap-2 text-sm">
          <input type="radio" value="withdraw" {...register('direction')} />
          Withdraw
        </label>
      </fieldset>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field
          label="Amount"
          htmlFor="contribution-amount"
          error={errors.amount?.message}
        >
          <Input
            id="contribution-amount"
            inputMode="decimal"
            autoComplete="off"
            aria-invalid={!!errors.amount}
            {...register('amount')}
          />
        </Field>
        <Field
          label="Date"
          htmlFor="contribution-date"
          error={errors.date?.message}
        >
          <Input
            id="contribution-date"
            type="date"
            aria-invalid={!!errors.date}
            {...register('date')}
          />
        </Field>
      </div>
      <Field label="Note" htmlFor="contribution-note">
        <Input id="contribution-note" maxLength={500} {...register('note')} />
      </Field>
      <FormError message={formError} />
      <FormActions>
        <Button variant="ghost" onClick={onDone}>
          Cancel
        </Button>
        <Button type="submit" disabled={isSubmitting}>
          Save
        </Button>
      </FormActions>
    </form>
  );
}
