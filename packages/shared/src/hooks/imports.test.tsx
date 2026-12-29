import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { setupServer } from 'msw/node';
import type { ReactNode } from 'react';
import { afterAll, afterEach, beforeAll, describe, expect, it } from 'vitest';
import { createApiClient, type Schemas } from '@kakeibo/api-client';
import {
  ApiError,
  ApiProvider,
  queryKeys,
  useCreateImport,
  useDeleteTransaction,
  useExportTransactions,
  useImports,
  usePreviewImport,
  useUndoImport,
} from '../index';

const base = 'http://api.test';
const server = setupServer();
beforeAll(() => server.listen({ onUnhandledRequest: 'error' }));
afterEach(() => server.resetHandlers());
afterAll(() => server.close());

const imported = {
  id: 'i1',
  sourceId: 's1',
  fileName: 'bank.csv',
  transactionCount: 2,
  createdAt: '2026-12-01T00:00:00Z',
};
const mapping: Schemas['CsvMapping'] = {
  delimiter: ';',
  headerLine: 1,
  dateColumn: 0,
  dateFormat: 'dmy',
  descriptionColumn: 1,
  amountColumn: 2,
  decimalSeparator: ',',
};
const moneyKeys = [
  queryKeys.sources,
  queryKeys.transactions,
  queryKeys.summary,
  queryKeys.imports,
];

function setup() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  for (const key of moneyKeys) queryClient.setQueryData([...key, 'seed'], 1);
  const client = createApiClient({ baseUrl: base });
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>
      <ApiProvider client={client}>{children}</ApiProvider>
    </QueryClientProvider>
  );
  const stale = () =>
    moneyKeys.map(
      (key) =>
        queryClient.getQueryState([...key, 'seed'])?.isInvalidated ?? false,
    );
  return { wrapper, stale };
}

const all = moneyKeys.map(() => true);
const none = moneyKeys.map(() => false);

describe('import hooks', () => {
  it('lists the imports', async () => {
    server.use(
      http.get(`${base}/imports`, () =>
        HttpResponse.json({ items: [imported] }),
      ),
    );
    const { wrapper } = setup();
    const { result } = renderHook(() => useImports(), { wrapper });
    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toEqual([imported]);
  });

  it('a preview sends the file and refreshes nothing', async () => {
    let body: unknown;
    server.use(
      http.post(`${base}/imports/preview`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json({
          columns: ['Data'],
          sample: [],
          mapping,
          rows: [],
        });
      }),
    );
    const { wrapper, stale } = setup();
    const { result } = renderHook(() => usePreviewImport(), { wrapper });
    const preview = await act(() =>
      result.current.mutateAsync({ sourceId: 's1', content: 'Data\n' }),
    );
    expect(body).toEqual({ sourceId: 's1', content: 'Data\n' });
    expect(preview.columns).toEqual(['Data']);
    expect(stale()).toEqual(none);
  });

  it.each([201, 200])(
    'creating an import (%i) refreshes money and the import list',
    async (status) => {
      server.use(
        http.post(`${base}/imports`, () =>
          HttpResponse.json({ imported: 1, skipped: 0 }, { status }),
        ),
      );
      const { wrapper, stale } = setup();
      const { result } = renderHook(() => useCreateImport(), { wrapper });
      const res = await act(() =>
        result.current.mutateAsync({
          sourceId: 's1',
          fileName: 'bank.csv',
          mapping,
          rows: [],
        }),
      );
      expect(res).toEqual({ imported: 1, skipped: 0 });
      expect(stale()).toEqual(all);
    },
  );

  it('undoing an import refreshes money and the import list', async () => {
    let deleted: unknown;
    server.use(
      http.delete(`${base}/imports/:id`, ({ params }) => {
        deleted = params.id;
        return new HttpResponse(null, { status: 204 });
      }),
    );
    const { wrapper, stale } = setup();
    const { result } = renderHook(() => useUndoImport(), { wrapper });
    await act(() => result.current.mutateAsync('i1'));
    expect(deleted).toBe('i1');
    expect(stale()).toEqual(all);
  });

  it('deleting a transaction refreshes the import counts', async () => {
    server.use(
      http.delete(
        `${base}/transactions/:id`,
        () => new HttpResponse(null, { status: 204 }),
      ),
    );
    const { wrapper, stale } = setup();
    const { result } = renderHook(() => useDeleteTransaction(), { wrapper });
    await act(() => result.current.mutateAsync('t1'));
    expect(stale()).toEqual(all);
  });
});

describe('transaction export', () => {
  const csv = new Uint8Array([0xef, 0xbb, 0xbf, 0x64, 0x61, 0x74, 0x65]);

  it('sends the filters without paging and returns the bytes with the BOM', async () => {
    let query = '';
    server.use(
      http.get(`${base}/transactions/export`, ({ request }) => {
        query = new URL(request.url).search;
        return new HttpResponse(csv, {
          headers: { 'Content-Type': 'text/csv; charset=utf-8' },
        });
      }),
    );
    const { wrapper } = setup();
    const { result } = renderHook(() => useExportTransactions(), { wrapper });
    const blob = await act(() =>
      result.current.mutateAsync({
        from: '2026-12-01',
        type: 'expense',
        limit: 10,
      }),
    );
    expect(query).toBe('?from=2026-12-01&type=expense');
    expect(new Uint8Array(await blob.arrayBuffer())).toEqual(csv);
  });

  it('fails with the problem detail', async () => {
    server.use(
      http.get(`${base}/transactions/export`, () =>
        HttpResponse.json(
          {
            type: 'about:blank',
            title: 'Bad Request',
            status: 400,
            detail: 'from is after to.',
          },
          {
            status: 400,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
      ),
    );
    const { wrapper } = setup();
    const { result } = renderHook(() => useExportTransactions(), { wrapper });
    const error = await act(() =>
      result.current.mutateAsync({}).catch((e: unknown) => e),
    );
    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({ status: 400, detail: 'from is after to.' });
  });
});
