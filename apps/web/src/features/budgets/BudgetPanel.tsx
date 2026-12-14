import { zodResolver } from '@hookform/resolvers/zod';
import {
  budgetFormSchema,
  centsToInput,
  formatMoney,
  isoWeekKey,
  money,
  monthOf,
  useBudget,
  usePutBudget,
  useSummary,
  type BudgetFormInput,
  type BudgetFormValues,
} from '@kakeibo/shared';
import { useState, type ReactNode } from 'react';
import { useForm } from 'react-hook-form';
import { toast } from 'sonner';
import { errorMessage, FormError } from '@/components/form';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Field } from '@/components/ui/field';
import { Input } from '@/components/ui/input';

function Stat({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div>
      <dt className="text-sm text-muted-foreground">{label}</dt>
      <dd className="tabular text-xl font-semibold">{children}</dd>
    </div>
  );
}

export function BudgetPanel({
  month,
  today,
}: {
  month: string;
  today: string;
}) {
  const budget = useBudget(month);
  const dayKey = month === monthOf(today) ? today : `${month}-01`;
  const weekKey = isoWeekKey(dayKey);
  const day = useSummary({ kind: 'day', key: dayKey });
  const week = useSummary({ kind: 'week', key: weekKey });
  const put = usePutBudget();
  const [formError, setFormError] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<BudgetFormInput, unknown, BudgetFormValues>({
    resolver: zodResolver(budgetFormSchema),
    values: budget.data
      ? { amount: centsToInput(budget.data.base.amountCents) }
      : undefined,
  });

  const submit = handleSubmit(async ({ amountCents }) => {
    setFormError(null);
    try {
      await put.mutateAsync({ month, amount: money(amountCents) });
      toast.success('Budget saved');
    } catch (error) {
      setFormError(errorMessage(error));
    }
  });

  if (budget.isError) return <FormError message={errorMessage(budget.error)} />;
  const data = budget.data;

  return (
    <div className="grid gap-6 lg:grid-cols-2">
      <Card>
        <CardHeader>
          <CardTitle>Monthly budget</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-4">
          {data ? (
            <dl className="grid grid-cols-3 gap-4">
              <Stat label="Base">{formatMoney(data.base)}</Stat>
              <Stat label="Extra income">{formatMoney(data.extra)}</Stat>
              <Stat label="Effective">{formatMoney(data.effective)}</Stat>
            </dl>
          ) : (
            <p className="text-sm text-muted-foreground">Loading…</p>
          )}
          {data?.baseSource === 'inherited' && data.inheritedFrom ? (
            <Badge className="w-fit">Inherited from {data.inheritedFrom}</Badge>
          ) : null}
          {data?.baseSource === 'none' ? (
            <Badge className="w-fit">No budget set</Badge>
          ) : null}
          <form onSubmit={submit} noValidate className="grid gap-3">
            <Field
              label="Monthly budget"
              htmlFor="budget-amount"
              error={errors.amount?.message}
              hint="Extra income marked “raises this month's budget” is added on top."
            >
              <Input
                id="budget-amount"
                inputMode="decimal"
                autoComplete="off"
                aria-invalid={!!errors.amount}
                {...register('amount')}
              />
            </Field>
            <FormError message={formError} />
            <Button
              type="submit"
              className="w-fit"
              disabled={isSubmitting || !data}
            >
              Save budget
            </Button>
          </form>
        </CardContent>
      </Card>
      <Card>
        <CardHeader>
          <CardTitle>Derived budgets</CardTitle>
        </CardHeader>
        <CardContent>
          <dl className="grid grid-cols-2 gap-4">
            <Stat label={`Day · ${dayKey}`}>
              {day.data ? formatMoney(day.data.budget) : '…'}
            </Stat>
            <Stat label={`Week · ${weekKey}`}>
              {week.data ? formatMoney(week.data.budget) : '…'}
            </Stat>
          </dl>
          <p className="mt-4 text-sm text-muted-foreground">
            Days split the effective budget evenly, with the leftover cents on
            the last day. A week adds up its days, so weeks that cross a month
            use each month&apos;s own budget.
          </p>
        </CardContent>
      </Card>
    </div>
  );
}
