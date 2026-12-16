import { Stack } from 'expo-router';
import { RecurringScreen } from '@/features/recurring/RecurringScreen';
import { useToday } from '@/lib/useToday';

export default function RecurringRoute() {
  const today = useToday();
  return (
    <>
      <Stack.Screen options={{ headerShown: true, title: 'Recurring' }} />
      <RecurringScreen today={today} />
    </>
  );
}
