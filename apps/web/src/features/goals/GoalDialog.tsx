import { zodResolver } from '@hookform/resolvers/zod';
import type { Schemas } from '@kakeibo/api-client';
import {
  centsToInput,
  goalFormSchema,
  money,
  useCreateGoal,
  useUpdateGoal,
  type GoalFormInput,
  type GoalFormValues,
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

const DEFAULT_COLOR = '#257de0';

export function GoalDialog({
  open,
  onOpenChange,
  goal,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  goal?: Schemas['Goal'];
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogTitle>{goal ? 'Edit goal' : 'New goal'}</DialogTitle>
        <DialogDescription>
          Goals earmark money without moving it between sources.
        </DialogDescription>
        <GoalForm goal={goal} onDone={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  );
}

function GoalForm({
  goal,
  onDone,
}: {
  goal?: Schemas['Goal'];
  onDone: () => void;
}) {
  const create = useCreateGoal();
  const update = useUpdateGoal();
  const [formError, setFormError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<GoalFormInput, unknown, GoalFormValues>({
    resolver: zodResolver(goalFormSchema),
    defaultValues: {
      name: goal?.name ?? '',
      target: goal ? centsToInput(goal.target.amountCents) : '',
      deadline: goal?.deadline ?? '',
      color: goal?.color ?? DEFAULT_COLOR,
    },
  });

  const submit = handleSubmit(async (v) => {
    setFormError(null);
    try {
      if (goal) {
        await update.mutateAsync({
          id: goal.id,
          name: v.name,
          target: money(v.targetCents),
          deadline: v.deadline ?? null,
          color: v.color,
        });
      } else {
        await create.mutateAsync({
          name: v.name,
          target: money(v.targetCents),
          ...(v.deadline ? { deadline: v.deadline } : {}),
          color: v.color,
        });
      }
      toast.success(goal ? 'Goal updated' : 'Goal created');
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  });

  return (
    <form onSubmit={submit} noValidate className="grid gap-4">
      <Field label="Name" htmlFor="goal-name" error={errors.name?.message}>
        <Input
          id="goal-name"
          aria-invalid={!!errors.name}
          {...register('name')}
        />
      </Field>
      <div className="grid gap-4 sm:grid-cols-2">
        <Field
          label="Target"
          htmlFor="goal-target"
          error={errors.target?.message}
        >
          <Input
            id="goal-target"
            inputMode="decimal"
            autoComplete="off"
            aria-invalid={!!errors.target}
            {...register('target')}
          />
        </Field>
        <Field
          label="Deadline"
          htmlFor="goal-deadline"
          error={errors.deadline?.message}
          hint="Optional"
        >
          <Input
            id="goal-deadline"
            type="date"
            aria-invalid={!!errors.deadline}
            {...register('deadline')}
          />
        </Field>
      </div>
      <Field label="Colour" htmlFor="goal-color" error={errors.color?.message}>
        <Input
          id="goal-color"
          type="color"
          className="w-20 p-1"
          {...register('color')}
        />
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
