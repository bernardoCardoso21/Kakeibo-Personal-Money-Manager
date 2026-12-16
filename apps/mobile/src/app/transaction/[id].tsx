import { todayLocal, useTransaction } from '@kakeibo/shared';
import { router, Stack, useLocalSearchParams } from 'expo-router';
import { useState } from 'react';
import { SafeAreaView } from 'react-native-safe-area-context';
import { ErrorState, Loading } from '@/components/ui';
import { TransactionEditor } from '@/features/transactions/TransactionEditor';
import { errorMessage } from '@/lib/errors';

export default function EditTransactionScreen() {
  const { id } = useLocalSearchParams<{ id: string }>();
  const [today] = useState(() => todayLocal());
  const { data, error, isPending, refetch } = useTransaction(id);
  return (
    <SafeAreaView
      edges={['bottom']}
      className="flex-1 bg-white dark:bg-zinc-950"
    >
      <Stack.Screen
        options={{ headerShown: true, title: 'Edit transaction' }}
      />
      {isPending ? (
        <Loading />
      ) : error ? (
        <ErrorState
          message={errorMessage(error)}
          onRetry={() => void refetch()}
        />
      ) : (
        <TransactionEditor
          today={today}
          transaction={data}
          onSaved={() => router.back()}
        />
      )}
    </SafeAreaView>
  );
}
