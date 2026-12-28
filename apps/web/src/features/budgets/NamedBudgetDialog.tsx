import { zodResolver } from '@hookform/resolvers/zod';
import type { Schemas } from '@kakeibo/api-client';
import {
  centsToInput,
  money,
  namedBudgetFormSchema,
  todayLocal,
  useCategories,
  useCreateNamedBudget,
  useUpdateNamedBudget,
  type NamedBudgetFormInput,
  type NamedBudgetFormValues,
} from '@kakeibo/shared';
import { useState } from 'react';
import { useForm, useWatch } from 'react-hook-form';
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
import { Input, NativeSelect } from '@/components/ui/input';

type NamedBudget = Schemas['NamedBudget'];

export function NamedBudgetDialog({
  open,
  onOpenChange,
  budget,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  budget?: NamedBudget;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogTitle>{budget ? 'Edit budget' : 'New budget'}</DialogTitle>
        <DialogDescription>
          {budget
            ? 'Changes apply to past periods too.'
            : 'Expenses in the categories you choose count automatically.'}
        </DialogDescription>
        <NamedBudgetForm budget={budget} onDone={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  );
}

function NamedBudgetForm({
  budget,
  onDone,
}: {
  budget?: NamedBudget;
  onDone: () => void;
}) {
  const create = useCreateNamedBudget();
  const update = useUpdateNamedBudget();
  const categories = useCategories({ kind: 'expense', includeArchived: true });
  const [formError, setFormError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    control,
    formState: { errors, isSubmitting },
  } = useForm<NamedBudgetFormInput, unknown, NamedBudgetFormValues>({
    resolver: zodResolver(namedBudgetFormSchema),
    defaultValues: {
      name: budget?.name ?? '',
      amount: budget ? centsToInput(budget.amount.amountCents) : '',
      categoryIds: budget?.categoryIds ?? [],
      period: budget?.period ?? 'month',
      intervalWeeks: String(budget?.intervalWeeks ?? 1),
      startDate: budget?.startWeek ?? todayLocal(),
    },
  });
  const period = useWatch({ control, name: 'period' });

  const submit = handleSubmit(async ({ amountCents, ...fields }) => {
    setFormError(null);
    const body = { ...fields, amount: money(amountCents) };
    try {
      if (budget) {
        await update.mutateAsync({ id: budget.id, ...body });
      } else {
        await create.mutateAsync(body);
      }
      toast.success(budget ? 'Budget updated' : 'Budget created');
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  });

  if (categories.isPending) {
    return <p className="text-sm text-muted-foreground">Loading…</p>;
  }
  if (!categories.data) {
    return <FormError message={errorMessage(categories.error)} />;
  }
  const offered = categories.data.filter(
    (c) => !c.archivedAt || budget?.categoryIds.includes(c.id),
  );

  return (
    <form onSubmit={submit} noValidate className="grid gap-4">
      <Field
        label="Name"
        htmlFor="named-budget-name"
        error={errors.name?.message}
      >
        <Input
          id="named-budget-name"
          autoComplete="off"
          aria-invalid={!!errors.name}
          {...register('name')}
        />
      </Field>
      <Field
        label="Amount"
        htmlFor="named-budget-amount"
        error={errors.amount?.message}
      >
        <Input
          id="named-budget-amount"
          inputMode="decimal"
          autoComplete="off"
          aria-invalid={!!errors.amount}
          {...register('amount')}
        />
      </Field>
      <fieldset
        className="min-w-0"
        aria-describedby={
          errors.categoryIds ? 'named-budget-categories-error' : undefined
        }
      >
        <legend className="mb-1.5 text-sm leading-none font-medium">
          Categories
        </legend>
        <div className="grid grid-cols-2 gap-x-4">
          {offered.map((c) => (
            <label
              key={c.id}
              className="flex min-w-0 items-center gap-2 py-1.5 text-sm"
            >
              <input
                type="checkbox"
                value={c.id}
                className="shrink-0"
                {...register('categoryIds')}
              />
              <span className="min-w-0 wrap-anywhere">
                {c.name}
                {c.archivedAt ? ' (archived)' : ''}
              </span>
            </label>
          ))}
        </div>
        {errors.categoryIds ? (
          <p
            id="named-budget-categories-error"
            role="alert"
            className="mt-1.5 text-xs text-destructive"
          >
            {errors.categoryIds.message}
          </p>
        ) : null}
      </fieldset>
      <Field label="Repeats" htmlFor="named-budget-period">
        <NativeSelect id="named-budget-period" {...register('period')}>
          <option value="weeks">Weekly</option>
          <option value="month">Monthly</option>
          <option value="year">Yearly</option>
        </NativeSelect>
      </Field>
      {period === 'weeks' ? (
        <div className="grid items-start gap-4 sm:grid-cols-2">
          <Field
            label="Number of weeks"
            htmlFor="named-budget-interval"
            error={errors.intervalWeeks?.message}
            hint="1 = every week, 2 = every two weeks…"
          >
            <Input
              id="named-budget-interval"
              inputMode="numeric"
              autoComplete="off"
              aria-invalid={!!errors.intervalWeeks}
              {...register('intervalWeeks')}
            />
          </Field>
          <Field
            label="Start date"
            htmlFor="named-budget-start"
            error={errors.startDate?.message}
            hint="Starts on the Monday of that week"
          >
            <Input
              id="named-budget-start"
              type="date"
              className="dark:scheme-dark"
              aria-invalid={!!errors.startDate}
              {...register('startDate')}
            />
          </Field>
        </div>
      ) : null}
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
