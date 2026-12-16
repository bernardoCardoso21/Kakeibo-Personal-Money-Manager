import type { Schemas } from '@kakeibo/api-client';
import { formatMoney, incomeBarGeometry, periodLabel } from '@kakeibo/shared';
import { useEffect } from 'react';
import { Text, View } from 'react-native';
import Animated, {
  useAnimatedStyle,
  useSharedValue,
  withTiming,
} from 'react-native-reanimated';
import { statusLabel } from '@/components/ui';

type Status = Schemas['BudgetStatus'];

const fillColor: Record<Status, string> = {
  ok: '#059669',
  warning: '#d97706',
  over: '#dc2626',
};

function AnimatedSegment({
  percent,
  left = 0,
  color,
  height,
  opacity = 1,
}: {
  percent: number;
  left?: number;
  color: string;
  height: string;
  opacity?: number;
}) {
  const width = useSharedValue(0);
  useEffect(() => {
    width.value = withTiming(percent, { duration: 600 });
  }, [percent, width]);
  const style = useAnimatedStyle(() => ({ width: `${width.value}%` }));
  return (
    <Animated.View
      className={`absolute top-1/2 ${height} -translate-y-1/2`}
      style={[{ left: `${left}%`, backgroundColor: color, opacity }, style]}
    />
  );
}

function LegendItem({
  label,
  value,
}: {
  label: string;
  value: Schemas['Money'];
}) {
  return (
    <View className="flex-row gap-1">
      <Text className="text-sm text-zinc-500">{label}</Text>
      <Text className="text-sm font-medium text-zinc-900 dark:text-zinc-50">
        {formatMoney(value)}
      </Text>
    </View>
  );
}

export function IncomeBar({ bar }: { bar: Schemas['IncomeBar'] }) {
  const g = incomeBarGeometry({
    receivedCents: bar.received.amountCents,
    expectedCents: bar.expected.amountCents,
    spentCents: bar.spent.amountCents,
  });
  const remaining = bar.remaining.amountCents;
  const remainingText =
    remaining < 0
      ? `${formatMoney(-remaining)} over`
      : `${formatMoney(remaining)} left`;
  const percent = Math.round(bar.percent);
  const label =
    `Income bar for ${periodLabel('month', bar.month)}: spent ${formatMoney(bar.spent)} ` +
    `of ${formatMoney(bar.capacity)} income (${percent}%). ` +
    `Received ${formatMoney(bar.received)}, expected ${formatMoney(bar.expected)}. ` +
    `${remainingText}. ${statusLabel[bar.status]}.`;

  return (
    <View className="gap-3">
      <View className="flex-row flex-wrap items-baseline justify-between gap-x-3">
        <View className="flex-row items-baseline gap-1">
          <Text className="text-3xl font-bold text-zinc-900 dark:text-zinc-50">
            {formatMoney(bar.spent)}
          </Text>
          <Text className="text-sm text-zinc-500">{`of ${formatMoney(bar.capacity)} income`}</Text>
        </View>
        <Text
          className={`text-sm font-medium ${remaining < 0 ? 'text-red-700 dark:text-red-400' : 'text-zinc-900 dark:text-zinc-50'}`}
        >
          {remainingText}
        </Text>
      </View>
      <View
        accessible
        role="progressbar"
        accessibilityLabel={label}
        accessibilityValue={{ min: 0, max: 100, now: Math.min(percent, 100) }}
        className="h-7 overflow-hidden rounded-md bg-zinc-200 dark:bg-zinc-800"
      >
        <AnimatedSegment percent={g.received} color="#0ea5e9" height="h-full" />
        <AnimatedSegment
          percent={g.expected}
          left={g.received}
          color="#0ea5e9"
          height="h-full"
          opacity={0.35}
        />
        <AnimatedSegment
          percent={g.spent}
          color={fillColor[bar.status]}
          height="h-3"
        />
      </View>
      <View className="flex-row flex-wrap gap-x-4 gap-y-1">
        <LegendItem label="Received" value={bar.received} />
        {bar.expected.amountCents > 0 ? (
          <LegendItem label="Expected" value={bar.expected} />
        ) : null}
      </View>
      <Text className="text-sm text-zinc-500">{statusLabel[bar.status]}</Text>
    </View>
  );
}
