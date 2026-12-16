import '../../global.css';
import { ApiProvider, AuthProvider, useAuth } from '@kakeibo/shared';
import {
  focusManager,
  QueryClient,
  QueryClientProvider,
} from '@tanstack/react-query';
import * as SplashScreen from 'expo-splash-screen';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useState } from 'react';
import { AppState } from 'react-native';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { session } from '@/lib/session';
import { OfflineScreen } from '@/features/auth/OfflineScreen';
import { GuardedStack } from '@/navigation/GuardedStack';

SplashScreen.preventAutoHideAsync();

export default function RootLayout() {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        defaultOptions: { queries: { staleTime: 30_000, retry: 1 } },
      }),
  );

  useEffect(() => {
    const sub = AppState.addEventListener('change', (state) =>
      focusManager.setFocused(state === 'active'),
    );
    return () => sub.remove();
  }, []);

  return (
    <GestureHandlerRootView style={{ flex: 1 }}>
      <SafeAreaProvider>
        <QueryClientProvider client={queryClient}>
          <ApiProvider client={session.client}>
            <AuthProvider session={session}>
              <StatusBar style="auto" />
              <Routes />
            </AuthProvider>
          </ApiProvider>
        </QueryClientProvider>
      </SafeAreaProvider>
    </GestureHandlerRootView>
  );
}

function Routes() {
  const { status, retry } = useAuth();

  useEffect(() => {
    if (status !== 'loading') SplashScreen.hideAsync();
  }, [status]);

  useEffect(() => {
    if (status !== 'offline') return;
    const sub = AppState.addEventListener('change', (state) => {
      if (state === 'active') void retry();
    });
    return () => sub.remove();
  }, [status, retry]);

  if (status === 'loading') return null;
  if (status === 'offline')
    return <OfflineScreen onRetry={() => void retry()} />;
  return <GuardedStack signedIn={status === 'authenticated'} />;
}
