import { zodResolver } from '@hookform/resolvers/zod';
import type { Schemas } from '@kakeibo/api-client';
import {
  categoryFormSchema,
  formatRate,
  todayLocal,
  useCreateCategory,
  useUpdateCategory,
  type CategoryFormInput,
  type CategoryFormValues,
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
import { Input, NativeSelect } from '@/components/ui/input';

const DEFAULT_COLOR = '#6366f1';

export function CategoryDialog({
  open,
  onOpenChange,
  category,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  category?: Schemas['Category'];
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogTitle>{category ? 'Edit category' : 'New category'}</DialogTitle>
        <DialogDescription>
          {category
            ? 'The kind of a category cannot change.'
            : 'Categories group your expenses or incomes in reports.'}
        </DialogDescription>
        <CategoryForm category={category} onDone={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  );
}

function CategoryForm({
  category,
  onDone,
}: {
  category?: Schemas['Category'];
  onDone: () => void;
}) {
  const create = useCreateCategory();
  const update = useUpdateCategory();
  const [formError, setFormError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    setValue,
    watch,
    formState: { errors, isSubmitting },
  } = useForm<CategoryFormInput, unknown, CategoryFormValues>({
    resolver: zodResolver(categoryFormSchema),
    defaultValues: {
      name: category?.name ?? '',
      kind: category?.kind ?? 'expense',
      color: category?.color ?? DEFAULT_COLOR,
      taxed: !!category?.tax,
      taxRate: category?.tax?.rateBps
        ? formatRate(category.tax.rateBps).replace('%', '')
        : '',
      taxFrom: category?.tax?.from ?? `${todayLocal().slice(0, 4)}-01-01`,
    },
  });
  const [kind, taxed] = watch(['kind', 'taxed']);

  const submit = handleSubmit(async (values) => {
    setFormError(null);
    try {
      if (category) {
        const taxChanged =
          values.tax?.from !== category.tax?.from ||
          values.tax?.rateBps !== category.tax?.rateBps;
        await update.mutateAsync({
          id: category.id,
          name: values.name,
          color: values.color,
          ...(taxChanged ? { tax: values.tax ?? null } : {}),
        });
      } else {
        await create.mutateAsync({
          name: values.name,
          kind: values.kind,
          color: values.color,
          tax: values.tax,
        });
      }
      toast.success(category ? 'Category updated' : 'Category created');
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  });

  return (
    <form onSubmit={submit} noValidate className="grid gap-4">
      <Field label="Name" htmlFor="category-name" error={errors.name?.message}>
        <Input
          id="category-name"
          aria-invalid={!!errors.name}
          {...register('name')}
        />
      </Field>
      <Field label="Kind" htmlFor="category-kind" error={errors.kind?.message}>
        <NativeSelect
          id="category-kind"
          disabled={!!category}
          {...register('kind', {
            onChange: () => setValue('taxed', false),
          })}
        >
          <option value="expense">Expense</option>
          <option value="income">Income</option>
        </NativeSelect>
      </Field>
      <Field
        label="Colour"
        htmlFor="category-color"
        error={errors.color?.message}
      >
        <Input
          id="category-color"
          type="color"
          className="w-20 p-1"
          {...register('color')}
        />
      </Field>
      <label className="flex items-center gap-2 text-sm">
        <input type="checkbox" {...register('taxed')} />
        {kind === 'income' ? 'Set aside for tax' : 'Counts as tax payments'}
      </label>
      {taxed ? (
        <div className="grid gap-4 sm:grid-cols-2">
          {kind === 'income' ? (
            <Field
              label="Tax rate (%)"
              htmlFor="category-tax-rate"
              error={errors.taxRate?.message}
              hint="Share of this income to keep for tax"
            >
              <Input
                id="category-tax-rate"
                inputMode="decimal"
                aria-invalid={!!errors.taxRate}
                {...register('taxRate')}
              />
            </Field>
          ) : null}
          <Field
            label="Counts from"
            htmlFor="category-tax-from"
            error={errors.taxFrom?.message}
            hint={
              kind === 'income'
                ? 'Applies to all income since this day'
                : 'Payments since this day lower the reserve'
            }
          >
            <Input
              id="category-tax-from"
              type="date"
              aria-invalid={!!errors.taxFrom}
              {...register('taxFrom')}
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
