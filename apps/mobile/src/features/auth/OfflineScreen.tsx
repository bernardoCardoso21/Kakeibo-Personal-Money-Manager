import { SafeAreaView } from 'react-native-safe-area-context';
import { ErrorState } from '@/components/ui';

export function OfflineScreen({ onRetry }: { onRetry: () => void }) {
  return (
    <SafeAreaView className="flex-1 bg-white dark:bg-zinc-950">
      <ErrorState
        message="Can't reach Kakeibo right now. You're still signed in; check your connection and try again."
        onRetry={onRetry}
      />
    </SafeAreaView>
  );
}
