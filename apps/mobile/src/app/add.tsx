import { todayLocal } from '@kakeibo/shared';
import { router, Stack } from 'expo-router';
import { useState } from 'react';
import { SafeAreaView } from 'react-native-safe-area-context';
import { QuickAddForm } from '@/features/quick-add/QuickAddForm';

export default function AddScreen() {
  const [today] = useState(() => todayLocal());
  return (
    <SafeAreaView
      edges={['bottom']}
      className="flex-1 bg-white dark:bg-zinc-950"
    >
      <Stack.Screen options={{ headerShown: true, title: 'New expense' }} />
      <QuickAddForm today={today} onSaved={() => router.back()} />
    </SafeAreaView>
  );
}
