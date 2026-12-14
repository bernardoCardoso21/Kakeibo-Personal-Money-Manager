import type { Schemas } from '@kakeibo/api-client';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { unwrap, useApi } from './api';
import { invalidateMoney, keys } from './keys';

export function useSources(options: { includeArchived?: boolean } = {}) {
  const api = useApi();
  const includeArchived = options.includeArchived ?? false;
  return useQuery({
    queryKey: [...keys.sources, { includeArchived }],
    queryFn: async () =>
      (
        await unwrap(
          api.GET('/sources', { params: { query: { includeArchived } } }),
        )
      ).items,
  });
}

function useSourceMutation<TVars, TData>(run: (vars: TVars) => Promise<TData>) {
  const qc = useQueryClient();
  return useMutation({ mutationFn: run, onSuccess: () => invalidateMoney(qc) });
}

export function useCreateSource() {
  const api = useApi();
  return useSourceMutation((body: Schemas['SourceCreate']) =>
    unwrap(api.POST('/sources', { body })),
  );
}

export function useUpdateSource() {
  const api = useApi();
  return useSourceMutation(
    ({ id, ...body }: { id: string } & Schemas['SourceUpdate']) =>
      unwrap(api.PATCH('/sources/{id}', { params: { path: { id } }, body })),
  );
}

export function useArchiveSource() {
  const api = useApi();
  return useSourceMutation((id: string) =>
    unwrap(api.POST('/sources/{id}/archive', { params: { path: { id } } })),
  );
}

export function useUnarchiveSource() {
  const api = useApi();
  return useSourceMutation((id: string) =>
    unwrap(api.POST('/sources/{id}/unarchive', { params: { path: { id } } })),
  );
}

export function useDeleteSource() {
  const api = useApi();
  return useSourceMutation((id: string) =>
    unwrap(api.DELETE('/sources/{id}', { params: { path: { id } } })),
  );
}

export function useAdjustSource() {
  const api = useApi();
  return useSourceMutation(
    ({ id, ...body }: { id: string } & Schemas['AdjustRequest']) =>
      unwrap(
        api.POST('/sources/{id}/adjust', { params: { path: { id } }, body }),
      ),
  );
}
