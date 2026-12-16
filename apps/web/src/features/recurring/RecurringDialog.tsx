import { zodResolver } from '@hookform/resolvers/zod';
import type { Schemas } from '@kakeibo/api-client';
import {
  centsToInput,
  money,
  recurringFormSchema,
  todayLocal,
  useCategories,
  useCreateRecurringRule,
  useSources,
  useUpdateRecurringRule,
  type RecurringFormInput,
  type RecurringFormValues,
} from '@kakeibo/shared';
import { useEffect, useRef, useState } from 'react';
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
import { WEEKDAYS } from '@kakeibo/shared';

type Rule = Schemas['RecurringRule'];

export function RecurringDialog({
  open,
  onOpenChange,
  rule,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  rule?: Rule;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto">
        <DialogTitle>
          {rule ? 'Edit recurring transaction' : 'New recurring transaction'}
        </DialogTitle>
        <DialogDescription>
          {rule
            ? 'Changes apply to future occurrences only.'
            : 'Posted automatically on schedule. A start date in the past posts the missed occurrences now.'}
        </DialogDescription>
        <RecurringForm rule={rule} onDone={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  );
}

function RecurringForm({ rule, onDone }: { rule?: Rule; onDone: () => void }) {
  const create = useCreateRecurringRule();
  const update = useUpdateRecurringRule();
  const [formError, setFormError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    control,
    setValue,
    formState: { errors, isSubmitting },
  } = useForm<RecurringFormInput, unknown, RecurringFormValues>({
    resolver: zodResolver(recurringFormSchema),
    defaultValues: {
      type: rule?.type ?? 'expense',
      amount: rule ? centsToInput(rule.amount.amountCents) : '',
      sourceId: rule?.sourceId ?? '',
      categoryId: rule?.categoryId ?? '',
      incomeKind: rule?.incomeKind,
      frequency: rule?.frequency ?? 'monthly',
      interval: String(rule?.interval ?? 1),
      dayOfMonth: rule?.dayOfMonth ? String(rule.dayOfMonth) : '',
      weekday: rule?.weekday ? String(rule.weekday) : '',
      startDate: rule?.startDate ?? todayLocal(),
      endDate: rule?.endDate ?? '',
      note: rule?.note ?? '',
    },
  });
  const type = useWatch({ control, name: 'type' });
  const frequency = useWatch({ control, name: 'frequency' });
  const sources = useSources({ includeArchived: !!rule });
  const categories = useCategories({ kind: type, includeArchived: !!rule });

  const firstType = useRef(type);
  useEffect(() => {
    if (type !== firstType.current) {
      firstType.current = type;
      setValue('categoryId', '');
    }
  }, [type, setValue]);

  const submit = handleSubmit(async (v) => {
    setFormError(null);
    const amount = money(v.amountCents);
    const income = v.type === 'income' ? { incomeKind: v.incomeKind } : {};
    try {
      if (rule) {
        await update.mutateAsync({
          id: rule.id,
          amount,
          sourceId: v.sourceId,
          categoryId: v.categoryId,
          ...income,
          frequency: v.frequency,
          interval: v.interval,
          dayOfMonth: v.dayOfMonth ?? null,
          weekday: v.weekday ?? null,
          endDate: v.endDate ?? null,
          note: v.note ?? null,
        });
      } else {
        await create.mutateAsync({
          type: v.type,
          amount,
          sourceId: v.sourceId,
          categoryId: v.categoryId,
          ...income,
          frequency: v.frequency,
          interval: v.interval,
          ...(v.dayOfMonth ? { dayOfMonth: v.dayOfMonth } : {}),
          ...(v.weekday ? { weekday: v.weekday } : {}),
          startDate: v.startDate,
          ...(v.endDate ? { endDate: v.endDate } : {}),
          ...(v.note ? { note: v.note } : {}),
        });
      }
      toast.success(rule ? 'Recurring updated' : 'Recurring created');
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  });

  // An uncontrolled select drops its value if it mounts before its options exist.
  if (rule && (sources.isPending || categories.isPending)) {
    return <p className="text-sm text-muted-foreground">Loading…</p>;
  }

  return (
    <form onSubmit={submit} noValidate className="grid gap-4">
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Type" htmlFor="rule-type">
          <NativeSelect id="rule-type" disabled={!!rule} {...register('type')}>
            <option value="expense">Expense</option>
            <option value="income">Income</option>
          </NativeSelect>
        </Field>
        <Field
          label="Amount"
          htmlFor="rule-amount"
          error={errors.amount?.message}
        >
          <Input
            id="rule-amount"
            inputMode="decimal"
            autoComplete="off"
            aria-invalid={!!errors.amount}
            {...register('amount')}
          />
        </Field>
        <Field
          label="Source"
          htmlFor="rule-source"
          error={errors.sourceId?.message}
        >
          <NativeSelect
            id="rule-source"
            aria-invalid={!!errors.sourceId}
            {...register('sourceId')}
          >
            <option value="">Choose a source</option>
            {(sources.data ?? []).map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </NativeSelect>
        </Field>
        <Field
          label="Category"
          htmlFor="rule-category"
          error={errors.categoryId?.message}
        >
          <NativeSelect
            id="rule-category"
            aria-invalid={!!errors.categoryId}
            {...register('categoryId')}
          >
            <option value="">Choose a category</option>
            {(categories.data ?? []).map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </NativeSelect>
        </Field>
        {type === 'income' ? (
          <Field
            label="Income kind"
            htmlFor="rule-income-kind"
            error={errors.incomeKind?.message}
          >
            <NativeSelect
              id="rule-income-kind"
              aria-invalid={!!errors.incomeKind}
              {...register('incomeKind')}
            >
              <option value="">Choose</option>
              <option value="regular">Regular</option>
              <option value="extra">Extra (adds to the budget)</option>
            </NativeSelect>
          </Field>
        ) : null}
      </div>

      <div className="grid gap-4 sm:grid-cols-3">
        <Field label="Repeats" htmlFor="rule-frequency">
          <NativeSelect id="rule-frequency" {...register('frequency')}>
            <option value="daily">Daily</option>
            <option value="weekly">Weekly</option>
            <option value="monthly">Monthly</option>
            <option value="yearly">Yearly</option>
          </NativeSelect>
        </Field>
        <Field
          label="Every"
          htmlFor="rule-interval"
          error={errors.interval?.message}
          hint="1 = every period, 2 = every other…"
        >
          <Input
            id="rule-interval"
            inputMode="numeric"
            aria-invalid={!!errors.interval}
            {...register('interval')}
          />
        </Field>
        {frequency === 'monthly' || frequency === 'yearly' ? (
          <Field
            label="Day of month"
            htmlFor="rule-day"
            error={errors.dayOfMonth?.message}
            hint="Empty = the start date's day; 29–31 fall back to month end"
          >
            <Input
              id="rule-day"
              inputMode="numeric"
              aria-invalid={!!errors.dayOfMonth}
              {...register('dayOfMonth')}
            />
          </Field>
        ) : null}
        {frequency === 'weekly' ? (
          <Field label="Weekday" htmlFor="rule-weekday">
            <NativeSelect id="rule-weekday" {...register('weekday')}>
              <option value="">Start date's weekday</option>
              {WEEKDAYS.map((name, i) => (
                <option key={name} value={String(i + 1)}>
                  {name}
                </option>
              ))}
            </NativeSelect>
          </Field>
        ) : null}
      </div>

      <div className="grid gap-4 sm:grid-cols-2">
        <Field
          label="Start date"
          htmlFor="rule-start"
          error={errors.startDate?.message}
        >
          <Input
            id="rule-start"
            type="date"
            disabled={!!rule}
            aria-invalid={!!errors.startDate}
            {...register('startDate')}
          />
        </Field>
        <Field
          label="End date"
          htmlFor="rule-end"
          error={errors.endDate?.message}
          hint="Optional"
        >
          <Input
            id="rule-end"
            type="date"
            aria-invalid={!!errors.endDate}
            {...register('endDate')}
          />
        </Field>
      </div>

      <Field label="Note" htmlFor="rule-note" error={errors.note?.message}>
        <Input id="rule-note" maxLength={500} {...register('note')} />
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
