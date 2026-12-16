import {
  formatMoney,
  periodKeyOf,
  periodLabel,
  shiftPeriod,
  useSummary,
  type PeriodKind,
} from '@kakeibo/shared';
import { useRef, useState } from 'react';
import { PanResponder, Pressable, ScrollView, Text, View } from 'react-native';
import {
  Card,
  ErrorState,
  Loading,
  statusLabel,
  statusText,
} from '@/components/ui';
import { errorMessage } from '@/lib/errors';
import { swipeStep } from './swipe';

const KINDS: Array<[PeriodKind, string]> = [
  ['day', 'Day'],
  ['week', 'Week'],
  ['month', 'Month'],
];

export function ReportsScreen({ today }: { today: string }) {
  const [kind, setKind] = useState<PeriodKind>('month');
  const currentKey = periodKeyOf(kind, today);
  const [key, setKey] = useState(currentKey);
  const atCurrent = key >= currentKey;

  const move = (n: number) => {
    const next = shiftPeriod(kind, key, n);
    if (next > currentKey) return;
    setKey(next);
  };
  const moveRef = useRef(move);
  moveRef.current = move;
  const pan = useRef(
    PanResponder.create({
      onMoveShouldSetPanResponder: (_, g) =>
        Math.abs(g.dx) > 20 && Math.abs(g.dx) > Math.abs(g.dy) * 2,
      onPanResponderRelease: (_, g) => {
        const step = swipeStep(g.dx);
        if (step) moveRef.current(step);
      },
    }),
  ).current;

  const { data, error, isPending, refetch } = useSummary({ kind, key });

  return (
    <View className="flex-1" {...pan.panHandlers}>
      <View className="flex-row gap-2 p-4 pb-2">
        {KINDS.map(([k, label]) => (
          <Pressable
            key={k}
            role="tab"
            accessibilityLabel={label}
            accessibilityState={{ selected: kind === k }}
            onPress={() => {
              setKind(k);
              setKey(periodKeyOf(k, today));
            }}
            className={`flex-1 items-center rounded-lg py-2 ${kind === k ? 'bg-emerald-600' : 'bg-zinc-200 dark:bg-zinc-800'}`}
          >
            <Text
              className={
                kind === k
                  ? 'font-semibold text-white'
                  : 'text-zinc-900 dark:text-zinc-50'
              }
            >
              {label}
            </Text>
          </Pressable>
        ))}
      </View>
      <View className="flex-row items-center justify-between px-4 pb-2">
        <Pressable
          role="button"
          accessibilityLabel="Previous period"
          onPress={() => move(-1)}
          className="p-2 active:opacity-60"
        >
          <Text className="text-xl text-zinc-900 dark:text-zinc-50">{'‹'}</Text>
        </Pressable>
        <Text className="text-base font-semibold text-zinc-900 dark:text-zinc-50">
          {periodLabel(kind, key)}
        </Text>
        <Pressable
          role="button"
          accessibilityLabel="Next period"
          disabled={atCurrent}
          onPress={() => move(1)}
          className={`p-2 active:opacity-60 ${atCurrent ? 'opacity-30' : ''}`}
        >
          <Text className="text-xl text-zinc-900 dark:text-zinc-50">{'›'}</Text>
        </Pressable>
      </View>
      {isPending ? (
        <Loading />
      ) : error ? (
        <ErrorState
          message={errorMessage(error)}
          onRetry={() => void refetch()}
        />
      ) : (
        <ScrollView contentContainerClassName="gap-3 p-4 pt-2">
          <View className="flex-row gap-3">
            <Total label="Income" cents={data.income.amountCents} />
            <Total label="Expenses" cents={data.expense.amountCents} />
          </View>
          <Card>
            <Text className="text-sm text-zinc-500">Budget</Text>
            {data.budget.amountCents === 0 ? (
              <Text className="text-base text-zinc-900 dark:text-zinc-50">
                No budget set for this period
              </Text>
            ) : (
              <>
                <Text className="text-xl font-semibold text-zinc-900 dark:text-zinc-50">
                  {`${formatMoney(data.spent)} of ${formatMoney(data.budget)}`}
                </Text>
                <Text className={`text-sm ${statusText[data.status]}`}>
                  {`${Math.round(data.percent)}% used · ${statusLabel[data.status]}`}
                </Text>
              </>
            )}
          </Card>
          <Card>
            <Text className="pb-1 text-sm text-zinc-500">By category</Text>
            {data.byCategory.length === 0 ? (
              <Text className="text-base text-zinc-900 dark:text-zinc-50">
                No expenses in this period
              </Text>
            ) : (
              <>
                <View
                  accessible
                  accessibilityLabel="Expenses by category"
                  className="h-4 flex-row overflow-hidden rounded-full bg-zinc-200 dark:bg-zinc-800"
                >
                  {data.byCategory.map((c) => (
                    <View
                      key={c.categoryId}
                      style={{ flex: c.percent, backgroundColor: c.color }}
                    />
                  ))}
                </View>
                {data.byCategory.map((c) => (
                  <View
                    key={c.categoryId}
                    className="flex-row items-center gap-2 pt-2"
                  >
                    <View
                      className="h-3 w-3 rounded-full"
                      style={{ backgroundColor: c.color }}
                    />
                    <Text className="flex-1 text-base text-zinc-900 dark:text-zinc-50">
                      {c.name}
                    </Text>
                    <Text className="text-sm text-zinc-500">{`${Math.round(c.percent)}%`}</Text>
                    <Text className="w-24 text-right text-base font-semibold text-zinc-900 dark:text-zinc-50">
                      {formatMoney(c.amount)}
                    </Text>
                  </View>
                ))}
              </>
            )}
          </Card>
        </ScrollView>
      )}
    </View>
  );
}

function Total({ label, cents }: { label: string; cents: number }) {
  return (
    <View className="flex-1">
      <Card>
        <Text className="text-sm text-zinc-500">{label}</Text>
        <Text className="text-xl font-semibold text-zinc-900 dark:text-zinc-50">
          {formatMoney(cents)}
        </Text>
      </Card>
    </View>
  );
}
