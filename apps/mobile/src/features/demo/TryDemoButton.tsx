import { useConfig } from '@kakeibo/shared';
import { useState } from 'react';
import { View } from 'react-native';
import { Button, FormError } from '@/components/form';
import { errorMessage } from '@/lib/errors';

export function TryDemoButton({ onDemo }: { onDemo: () => Promise<void> }) {
  const { data } = useConfig();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  if (!data?.demoMode) return null;

  const start = async () => {
    setPending(true);
    setError(null);
    try {
      await onDemo();
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setPending(false);
    }
  };

  return (
    <View className="mt-4 gap-3">
      <Button
        label="Try the demo"
        variant="secondary"
        disabled={pending}
        onPress={() => void start()}
      />
      <FormError message={error} />
    </View>
  );
}
