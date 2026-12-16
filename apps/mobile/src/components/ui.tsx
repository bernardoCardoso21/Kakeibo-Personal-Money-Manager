import type { Schemas } from '@kakeibo/api-client';
import type { ReactNode } from 'react';
import { ActivityIndicator, Pressable, Text, View } from 'react-native';

export function Card({ children }: { children: ReactNode }) {
  return (
    <View className="gap-1 rounded-2xl bg-zinc-100 p-4 dark:bg-zinc-900">
      {children}
    </View>
  );
}

export function Loading() {
  return (
    <View className="flex-1 items-center justify-center">
      <ActivityIndicator accessibilityLabel="Loading" />
    </View>
  );
}

export function ErrorState({
  message,
  onRetry,
}: {
  message: string;
  onRetry: () => void;
}) {
  return (
    <View className="flex-1 items-center justify-center gap-3 p-6">
      <Text className="text-center text-base text-zinc-700 dark:text-zinc-300">
        {message}
      </Text>
      <Pressable
        role="button"
        accessibilityLabel="Retry"
        onPress={onRetry}
        className="rounded-lg bg-zinc-900 px-4 py-2 active:opacity-80 dark:bg-zinc-100"
      >
        <Text className="font-semibold text-white dark:text-zinc-900">
          Retry
        </Text>
      </Pressable>
    </View>
  );
}

export const statusLabel: Record<Schemas['BudgetStatus'], string> = {
  ok: 'On track',
  warning: 'Close to the limit',
  over: 'Over budget',
};

export const statusText: Record<Schemas['BudgetStatus'], string> = {
  ok: 'text-emerald-700 dark:text-emerald-400',
  warning: 'text-amber-700 dark:text-amber-400',
  over: 'text-red-700 dark:text-red-400',
};
