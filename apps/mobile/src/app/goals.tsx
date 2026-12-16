import { Stack } from 'expo-router';
import { GoalsScreen } from '@/features/goals/GoalsScreen';
import { useToday } from '@/lib/useToday';

export default function GoalsRoute() {
  const today = useToday();
  return (
    <>
      <Stack.Screen options={{ headerShown: true, title: 'Goals' }} />
      <GoalsScreen today={today} />
    </>
  );
}
