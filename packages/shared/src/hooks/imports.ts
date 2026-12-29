import type { Schemas } from '@kakeibo/api-client';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { unwrap, useApi } from './api';
import { invalidateMoney, keys } from './keys';

export function useImports() {
  const api = useApi();
  return useQuery({
    queryKey: [...keys.imports, 'list'],
    queryFn: () => unwrap(api.GET('/imports')),
    select: (data) => data.items,
  });
}

export function usePreviewImport() {
  const api = useApi();
  return useMutation({
    mutationFn: (body: Schemas['ImportPreviewRequest']) =>
      unwrap(api.POST('/imports/preview', { body })),
  });
}

export function useCreateImport() {
  const api = useApi();
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: Schemas['ImportCreate']) =>
      unwrap(api.POST('/imports', { body })),
    onSuccess: () => invalidateMoney(qc),
  });
}

export function useUndoImport() {
  const api = useApi();
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: string) =>
      unwrap(api.DELETE('/imports/{id}', { params: { path: { id } } })),
    onSuccess: () => invalidateMoney(qc),
  });
}
