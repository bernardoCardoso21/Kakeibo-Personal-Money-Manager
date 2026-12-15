import type { Schemas } from '@kakeibo/api-client';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { unwrap, useApi } from './api';
import { keys } from './keys';

export function useGoals(opts: { includeArchived?: boolean } = {}) {
  const api = useApi();
  return useQuery({
    queryKey: [...keys.goals, 'list', opts],
    queryFn: () =>
      unwrap(
        api.GET('/goals', {
          params: { query: { includeArchived: opts.includeArchived } },
        }),
      ),
    select: (data) => data.items,
  });
}

export function useGoal(id: string | undefined) {
  const api = useApi();
  return useQuery({
    queryKey: [...keys.goals, 'one', id],
    enabled: !!id,
    queryFn: () =>
      unwrap(api.GET('/goals/{id}', { params: { path: { id: id! } } })),
  });
}

// Goals feed allocated and free money on the dashboard.
function useGoalMutation<TVars, TData>(run: (vars: TVars) => Promise<TData>) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: run,
    onSuccess: () =>
      Promise.all(
        [keys.goals, keys.dashboard].map((queryKey) =>
          qc.invalidateQueries({ queryKey }),
        ),
      ),
  });
}

export function useCreateGoal() {
  const api = useApi();
  return useGoalMutation((body: Schemas['GoalCreate']) =>
    unwrap(api.POST('/goals', { body })),
  );
}

export function useUpdateGoal() {
  const api = useApi();
  return useGoalMutation(
    ({ id, ...body }: { id: string } & Schemas['GoalUpdate']) =>
      unwrap(api.PATCH('/goals/{id}', { params: { path: { id } }, body })),
  );
}

export function useDeleteGoal() {
  const api = useApi();
  return useGoalMutation((id: string) =>
    unwrap(api.DELETE('/goals/{id}', { params: { path: { id } } })),
  );
}

export function useCreateContribution() {
  const api = useApi();
  return useGoalMutation(
    ({ goalId, ...body }: { goalId: string } & Schemas['ContributionCreate']) =>
      unwrap(
        api.POST('/goals/{id}/contributions', {
          params: { path: { id: goalId } },
          body,
        }),
      ),
  );
}

export function useDeleteContribution() {
  const api = useApi();
  return useGoalMutation(
    ({ goalId, contributionId }: { goalId: string; contributionId: string }) =>
      unwrap(
        api.DELETE('/goals/{id}/contributions/{cid}', {
          params: { path: { id: goalId, cid: contributionId } },
        }),
      ),
  );
}
