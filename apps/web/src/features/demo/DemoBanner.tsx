import { useConfig } from '@kakeibo/shared';

export function DemoBanner() {
  const { data } = useConfig();
  if (!data?.demoMode) return null;
  return (
    <div
      role="status"
      className="border-b bg-accent px-4 py-2 text-center text-sm font-medium text-accent-foreground"
    >
      Demo — data resets daily at 00:05 Lisbon time
    </div>
  );
}
