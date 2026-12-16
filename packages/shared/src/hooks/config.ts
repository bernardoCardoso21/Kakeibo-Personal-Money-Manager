import { useQuery } from '@tanstack/react-query';
import { unwrap, useApi } from './api';

export function useConfig() {
  const api = useApi();
  return useQuery({
    queryKey: ['config'],
    queryFn: () => unwrap(api.GET('/config')),
    staleTime: Infinity,
  });
}
