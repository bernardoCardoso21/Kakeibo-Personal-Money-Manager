import { useConfig } from '@kakeibo/shared';
import { useState } from 'react';
import { errorMessage, FormError } from '@/components/form';
import { Button } from '@/components/ui/button';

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
    <div className="mt-4 grid gap-3 border-t pt-4">
      <Button
        type="button"
        variant="secondary"
        disabled={pending}
        onClick={() => void start()}
      >
        Try the demo
      </Button>
      <FormError message={error} />
    </div>
  );
}
