import { formatMoney, useDashboard } from '@kakeibo/shared';
import { RefreshControl, ScrollView, Text } from 'react-native';
import {
  Card,
  ErrorState,
  Loading,
  statusLabel,
  statusText,
} from '@/components/ui';
import { errorMessage } from '@/lib/errors';
import { DemoBanner } from '@/features/demo/DemoBanner';
import { IncomeBar } from './IncomeBar';

export function HomeScreen() {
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
      <DemoBanner />
      <Card>
        <Text className="text-sm text-zinc-500">Safe to spend today</Text>
        <Text className="text-4xl font-bold text-zinc-900 dark:text-zinc-50">
          {formatMoney(data.safeToSpendToday)}
        </Text>
      </Card>
      <Card>
        <IncomeBar bar={data.incomeBar} />
      </Card>
      <Card>
        <Text className="text-sm text-zinc-500">Spent this month</Text>
        <Text className="text-xl font-semibold text-zinc-900 dark:text-zinc-50">
          {`${formatMoney(budget.spent)} of ${formatMoney(budget.effective)}`}
        </Text>
        <Text className={`text-sm ${statusText[budget.status]}`}>
          {statusLabel[budget.status]}
        </Text>
      </Card>
      <Card>
        <Text className="text-sm text-zinc-500">Net worth</Text>
        <Text className="text-xl font-semibold text-zinc-900 dark:text-zinc-50">
          {formatMoney(data.netWorth)}
        </Text>
        <Text className="text-sm text-zinc-500">
          {`${formatMoney(data.allocatedToGoals)} in goals`}
        </Text>
        <Text className="text-sm text-zinc-500">
          {`${formatMoney(data.freeMoney)} free`}
        </Text>
      </Card>
    </ScrollView>
  );
}
