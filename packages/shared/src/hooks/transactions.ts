import type { Schemas } from '@kakeibo/api-client';
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from '@tanstack/react-query';
import { unwrap, useApi } from './api';
import { invalidateMoney, keys } from './keys';

export interface TransactionFilters {
  from?: string;
  to?: string;
  type?: Schemas['TransactionType'];
  sourceId?: string;
  categoryId?: string;
  q?: string;
  minCents?: number;
  maxCents?: number;
  limit?: number;
}

export function useTransactions(filters: TransactionFilters = {}) {
  const api = useApi();
  return useInfiniteQuery({
    queryKey: [...keys.transactions, 'list', filters],
    initialPageParam: undefined as string | undefined,
    queryFn: ({ pageParam }) =>
      unwrap(
        api.GET('/transactions', {
          params: { query: { ...filters, cursor: pageParam } },
        }),
      ),
    getNextPageParam: (page) => page.nextCursor,
  });
}

export function useTransaction(id: string | undefined) {
  const api = useApi();
  return useQuery({
    queryKey: [...keys.transactions, 'one', id],
    enabled: !!id,
    queryFn: () =>
      unwrap(api.GET('/transactions/{id}', { params: { path: { id: id! } } })),
  });
}

function useTransactionMutation<TVars, TData>(
  run: (vars: TVars) => Promise<TData>,
) {
  const qc = useQueryClient();
  return useMutation({ mutationFn: run, onSuccess: () => invalidateMoney(qc) });
}

export function useCreateTransaction() {
  const api = useApi();
  return useTransactionMutation((body: Schemas['TransactionCreate']) =>
    unwrap(api.POST('/transactions', { body })),
  );
}

export function useUpdateTransaction() {
  const api = useApi();
  return useTransactionMutation(
    ({ id, ...body }: { id: string } & Schemas['TransactionUpdate']) =>
      unwrap(
        api.PATCH('/transactions/{id}', { params: { path: { id } }, body }),
      ),
  );
}

export function useDeleteTransaction() {
  const api = useApi();
  return useTransactionMutation((id: string) =>
    unwrap(api.DELETE('/transactions/{id}', { params: { path: { id } } })),
  );
}

export function useCreateTransfer() {
  const api = useApi();
  return useTransactionMutation((body: Schemas['TransferCreate']) =>
    unwrap(api.POST('/transfers', { body })),
  );
}

export function useExportTransactions() {
  const api = useApi();
  return useMutation({
    mutationFn: (filters: TransactionFilters) => {
      const query = { ...filters };
      delete query.limit;
      return unwrap(
        api.GET('/transactions/export', {
          params: { query },
          parseAs: 'blob',
        }),
      );
    },
  });
}
