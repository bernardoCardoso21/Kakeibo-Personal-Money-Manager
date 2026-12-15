import { useCategories, useSources } from '@kakeibo/shared';
import { useMemo } from 'react';

export function useLookups() {
  const sources = useSources({ includeArchived: true });
  const categories = useCategories({ includeArchived: true });
  return useMemo(
    () => ({
      source: new Map((sources.data ?? []).map((s) => [s.id, s])),
      category: new Map((categories.data ?? []).map((c) => [c.id, c])),
    }),
    [sources.data, categories.data],
  );
}
