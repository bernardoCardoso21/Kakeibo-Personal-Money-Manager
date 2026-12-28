import type { Schemas } from '@kakeibo/api-client';
import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import { unwrap, useApi } from './api';
import { keys } from './keys';

export function useNamedBudgets(opts: { includeArchived?: boolean } = {}) {
  const api = useApi();
  return useQuery({
    queryKey: [...keys.namedBudgets, 'list', opts],
    queryFn: () =>
      unwrap(
        api.GET('/named-budgets', {
          params: { query: { includeArchived: opts.includeArchived } },
        }),
      ),
    select: (data) => data.items,
  });
}

export function useNamedBudget(id: string, date: string | undefined) {
  const api = useApi();
  return useQuery({
    queryKey: [...keys.namedBudgets, 'one', id, date],
    enabled: !!date,
    placeholderData: keepPreviousData,
    queryFn: () =>
      unwrap(
        api.GET('/named-budgets/{id}', {
          params: { path: { id }, query: { date } },
        }),
      ),
  });
}

// Named budgets only read transactions, so nothing else goes stale.
function useNamedBudgetMutation<TVars, TData>(
  run: (vars: TVars) => Promise<TData>,
) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: run,
    onSuccess: () => qc.invalidateQueries({ queryKey: keys.namedBudgets }),
  });
}

export function useCreateNamedBudget() {
  const api = useApi();
  return useNamedBudgetMutation((body: Schemas['NamedBudgetCreate']) =>
    unwrap(api.POST('/named-budgets', { body })),
  );
}

export function useUpdateNamedBudget() {
  const api = useApi();
  return useNamedBudgetMutation(
    ({ id, ...body }: { id: string } & Schemas['NamedBudgetUpdate']) =>
      unwrap(
        api.PATCH('/named-budgets/{id}', { params: { path: { id } }, body }),
      ),
  );
}

export function useDeleteNamedBudget() {
  const api = useApi();
  return useNamedBudgetMutation((id: string) =>
    unwrap(api.DELETE('/named-budgets/{id}', { params: { path: { id } } })),
  );
}
