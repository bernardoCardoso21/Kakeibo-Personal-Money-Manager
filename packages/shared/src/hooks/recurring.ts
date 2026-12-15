import type { Schemas } from '@kakeibo/api-client';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { unwrap, useApi } from './api';
import { invalidateMoney, keys } from './keys';

export function useRecurringRules() {
  const api = useApi();
  return useQuery({
    queryKey: [...keys.recurring, 'list'],
    queryFn: () => unwrap(api.GET('/recurring')),
    select: (data) => data.items,
  });
}

export function useUpcomingRecurring(days = 30) {
  const api = useApi();
  return useQuery({
    queryKey: [...keys.recurring, 'upcoming', days],
    queryFn: () =>
      unwrap(api.GET('/recurring/upcoming', { params: { query: { days } } })),
    select: (data) => data.items,
  });
}

// A rule change can post past occurrences and changes expected income, so it refreshes the money views too.
function useRecurringMutation<TVars, TData>(
  run: (vars: TVars) => Promise<TData>,
) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: run,
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: keys.recurring }),
        invalidateMoney(qc),
      ]),
  });
}

export function useCreateRecurringRule() {
  const api = useApi();
  return useRecurringMutation((body: Schemas['RecurringRuleCreate']) =>
    unwrap(api.POST('/recurring', { body })),
  );
}

export function useUpdateRecurringRule() {
  const api = useApi();
  return useRecurringMutation(
    ({ id, ...body }: { id: string } & Schemas['RecurringRuleUpdate']) =>
      unwrap(api.PATCH('/recurring/{id}', { params: { path: { id } }, body })),
  );
}

export function useDeleteRecurringRule() {
  const api = useApi();
  return useRecurringMutation((id: string) =>
    unwrap(api.DELETE('/recurring/{id}', { params: { path: { id } } })),
  );
}

export function usePauseRecurringRule() {
  const api = useApi();
  return useRecurringMutation((id: string) =>
    unwrap(api.POST('/recurring/{id}/pause', { params: { path: { id } } })),
  );
}

export function useResumeRecurringRule() {
  const api = useApi();
  return useRecurringMutation((id: string) =>
    unwrap(api.POST('/recurring/{id}/resume', { params: { path: { id } } })),
  );
}
