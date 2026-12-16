import { useQuery } from '@tanstack/react-query';

export function useConfig() {
  return useQuery({
    queryKey: ['config'],
    queryFn: () => Promise.resolve({ demoMode: false }),
  });
}
