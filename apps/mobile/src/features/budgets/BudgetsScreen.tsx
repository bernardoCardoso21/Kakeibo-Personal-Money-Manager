import { formatMoney, periodLabel, useDashboard } from '@kakeibo/shared';
import { RefreshControl, ScrollView, Text, View } from 'react-native';
import {
  Card,
  ErrorState,
  Loading,
  statusLabel,
  statusText,
} from '@/components/ui';
import { errorMessage } from '@/lib/errors';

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
    </ScrollView>
  );
}
