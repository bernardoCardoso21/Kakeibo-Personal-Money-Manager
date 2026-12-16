import { Stack } from 'expo-router';
import { SourcesScreen } from '@/features/sources/SourcesScreen';
import { useToday } from '@/lib/useToday';

export default function SourcesRoute() {
  const today = useToday();
  return (
    <>
      <Stack.Screen options={{ headerShown: true, title: 'Sources' }} />
      <SourcesScreen today={today} />
    </>
  );
}
