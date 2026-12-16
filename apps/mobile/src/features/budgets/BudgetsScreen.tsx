import {
  budgetFormSchema,
  centsToInput,
  formatMoney,
  money,
  periodLabel,
  useBudget,
  useDashboard,
  usePutBudget,
} from '@kakeibo/shared';
import { useState } from 'react';
import { RefreshControl, ScrollView, Text, View } from 'react-native';
import { Button, Field, FormError } from '@/components/form';
import {
  Card,
  ErrorState,
  Loading,
  statusLabel,
  statusText,
} from '@/components/ui';
import { errorMessage } from '@/lib/errors';
import { parseForm } from '@/lib/forms';

export function BudgetsScreen() {
  const { data, error, isPending, refetch, isRefetching } = useDashboard();
  if (isPending) return <Loading />;
  if (error)
    return (
      <ErrorState
        message={errorMessage(error)}
        onRetry={() => void refetch()}
      />
    );
  const budget = data.monthBudget;
  const rows: Array<[string, number]> = [
    ['Budget', budget.effective.amountCents],
    ['Spent', budget.spent.amountCents],
    ['Remaining', budget.remaining.amountCents],
  ];
  return (
    <ScrollView
      contentContainerClassName="gap-3 p-4"
      refreshControl={
        <RefreshControl
          refreshing={isRefetching}
          onRefresh={() => void refetch()}
        />
      }
    >
      <Text className="text-lg font-semibold text-zinc-900 dark:text-zinc-50">
        {periodLabel('month', data.incomeBar.month)}
      </Text>
      <Card>
        {rows.map(([label, cents]) => (
          <View key={label} className="flex-row justify-between py-1">
            <Text className="text-base text-zinc-600 dark:text-zinc-400">
              {label}
            </Text>
            <Text className="text-base font-semibold text-zinc-900 dark:text-zinc-50">
              {formatMoney(cents)}
            </Text>
          </View>
        ))}
        <Text className={`pt-2 text-sm ${statusText[budget.status]}`}>
          {`${Math.round(budget.percent)}% used · ${statusLabel[budget.status]}`}
        </Text>
      </Card>
      <MonthBudgetCard month={data.incomeBar.month} />
    </ScrollView>
  );
}

function daysInMonth(month: string): number {
  const [y = 0, m = 1] = month.split('-').map(Number);
  return new Date(Date.UTC(y, m, 0)).getUTCDate();
}

function MonthBudgetCard({ month }: { month: string }) {
  const budget = useBudget(month);
  const put = usePutBudget();
  const [amount, setAmount] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [formError, setFormError] = useState<string | null>(null);

  if (budget.isPending) return null;
  if (budget.error) return <FormError message={errorMessage(budget.error)} />;
  const b = budget.data;
  const daily = Math.floor(b.effective.amountCents / daysInMonth(month));
  const value = amount ?? centsToInput(b.base.amountCents);

  async function save() {
    const parsed = parseForm(budgetFormSchema, { amount: value });
    if (parsed.errors) return setError(parsed.errors.amount ?? null);
    setError(null);
    setFormError(null);
    try {
      await put.mutateAsync({ month, amount: money(parsed.data.amountCents) });
      setAmount(null);
    } catch (e) {
      setFormError(errorMessage(e));
    }
  }

  const rows: Array<[string, number]> = [
    ['Base budget', b.base.amountCents],
    ['Extra income', b.extra.amountCents],
    ['Effective budget', b.effective.amountCents],
  ];
  return (
    <Card>
      {rows.map(([label, cents]) => (
        <View key={label} className="flex-row justify-between py-1">
          <Text className="text-base text-zinc-600 dark:text-zinc-400">
            {label}
          </Text>
          <Text className="text-base font-semibold text-zinc-900 dark:text-zinc-50">
            {formatMoney(cents)}
          </Text>
        </View>
      ))}
      {b.baseSource === 'inherited' && b.inheritedFrom ? (
        <Text className="text-sm text-zinc-500">{`Inherited from ${periodLabel('month', b.inheritedFrom)}`}</Text>
      ) : null}
      <Text className="text-sm text-zinc-500">{`About ${formatMoney(daily)} per day`}</Text>
      <Text className="pb-2 text-sm text-zinc-500">{`About ${formatMoney(daily * 7)} per week`}</Text>
      <Field
        label="Monthly budget"
        value={value}
        onChangeText={setAmount}
        keyboardType="decimal-pad"
        error={error ?? undefined}
      />
      <FormError message={formError} />
      <Button
        label="Save"
        accessibilityLabel="Save budget"
        disabled={put.isPending}
        onPress={() => void save()}
      />
    </Card>
  );
}
