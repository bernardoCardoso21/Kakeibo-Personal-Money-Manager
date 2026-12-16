import { Stack } from 'expo-router';

export function GuardedStack({ signedIn }: { signedIn: boolean }) {
  return (
    <Stack screenOptions={{ headerShown: false }}>
      <Stack.Protected guard={signedIn}>
        <Stack.Screen name="(tabs)" />
        <Stack.Screen name="add" options={{ presentation: 'modal' }} />
        <Stack.Screen name="transaction/[id]" />
        <Stack.Screen name="budget" />
        <Stack.Screen name="sources" />
        <Stack.Screen name="recurring" />
        <Stack.Screen name="goals" />
        <Stack.Screen name="categories" />
      </Stack.Protected>
      <Stack.Protected guard={!signedIn}>
        <Stack.Screen name="login" />
      </Stack.Protected>
    </Stack>
  );
}
