import type { Schemas } from '@kakeibo/api-client';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { unwrap, useApi } from './api';
import { invalidateMoney, keys } from './keys';

export function useCategories(
  options: { kind?: Schemas['CategoryKind']; includeArchived?: boolean } = {},
) {
  const api = useApi();
  const { kind, includeArchived = false } = options;
  return useQuery({
    queryKey: [...keys.categories, { kind, includeArchived }],
    queryFn: async () =>
      (
        await unwrap(
          api.GET('/categories', {
            params: { query: { kind, includeArchived } },
          }),
        )
      ).items,
  });
}

function useCategoryMutation<TVars, TData>(
  run: (vars: TVars) => Promise<TData>,
) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: run,
    onSuccess: () =>
      Promise.all([
        qc.invalidateQueries({ queryKey: keys.categories }),
        invalidateMoney(qc),
      ]),
  });
}

export function useCreateCategory() {
  const api = useApi();
  return useCategoryMutation((body: Schemas['CategoryCreate']) =>
    unwrap(api.POST('/categories', { body })),
  );
}

export function useUpdateCategory() {
  const api = useApi();
  return useCategoryMutation(
    ({ id, ...body }: { id: string } & Schemas['CategoryUpdate']) =>
      unwrap(api.PATCH('/categories/{id}', { params: { path: { id } }, body })),
  );
}

export function useArchiveCategory() {
  const api = useApi();
  return useCategoryMutation((id: string) =>
    unwrap(api.POST('/categories/{id}/archive', { params: { path: { id } } })),
  );
}
