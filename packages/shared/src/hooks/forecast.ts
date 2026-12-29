import { useQuery } from '@tanstack/react-query';
import { unwrap, useApi } from './api';
import { keys } from './keys';

export function useForecast(months: number) {
  const api = useApi();
  return useQuery({
    queryKey: [...keys.forecast, months],
    queryFn: () =>
      unwrap(api.GET('/forecast', { params: { query: { months } } })),
  });
}
