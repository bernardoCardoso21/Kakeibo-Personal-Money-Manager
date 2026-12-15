import { useQuery } from '@tanstack/react-query';
import { unwrap, useApi } from './api';
import { keys } from './keys';

export function useDashboard() {
  const api = useApi();
  return useQuery({
    queryKey: keys.dashboard,
    queryFn: () => unwrap(api.GET('/dashboard')),
  });
}
