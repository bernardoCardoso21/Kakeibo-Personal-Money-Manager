import { todayLocal } from '@kakeibo/shared';
import { router, Stack } from 'expo-router';
import { useState } from 'react';
import { SafeAreaView } from 'react-native-safe-area-context';
import { NewTransaction } from '@/features/transactions/TransactionEditor';

export default function AddScreen() {
  const [today] = useState(() => todayLocal());
  return (
    <SafeAreaView
      edges={['bottom']}
      className="flex-1 bg-white dark:bg-zinc-950"
    >
      <Stack.Screen options={{ headerShown: true, title: 'New transaction' }} />
      <NewTransaction today={today} onSaved={() => router.back()} />
    </SafeAreaView>
  );
}
