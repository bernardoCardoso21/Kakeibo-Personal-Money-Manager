import { useQuery } from '@tanstack/react-query';
import { unwrap, useApi } from './api';
import { keys } from './keys';

export function useTaxReserve({ enabled = true }: { enabled?: boolean } = {}) {
  const api = useApi();
  return useQuery({
    queryKey: keys.taxReserve,
    queryFn: () => unwrap(api.GET('/tax-reserve')),
    enabled,
  });
}
