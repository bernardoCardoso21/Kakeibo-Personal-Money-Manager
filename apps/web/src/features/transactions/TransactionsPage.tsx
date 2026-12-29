import type { Schemas } from '@kakeibo/api-client';
import {
  dayHeading,
  formatMoney,
  money,
  todayLocal,
  useCategories,
  useCreateTransaction,
  useCreateTransfer,
  useDeleteTransaction,
  useExportTransactions,
  useSources,
  useTransactions,
  type TransactionFilters,
} from '@kakeibo/shared';
import { Link } from '@tanstack/react-router';
import { ArrowRight, Download, Plus, Trash2, Upload } from 'lucide-react';
import { useEffect, useMemo, useRef, useState } from 'react';
import { toast } from 'sonner';
import { errorMessage, FormError } from '@/components/form';
import { EmptyState, PageHeader } from '@/components/page';
import { Button } from '@/components/ui/button';
import { Input, NativeSelect } from '@/components/ui/input';
import { signedAmount } from '@/lib/amounts';
import { downloadBlob } from '@/lib/download';
import { TransactionDrawer } from './TransactionDrawer';

type Transaction = Schemas['Transaction'];

function useDebounced<T>(value: T, ms: number): T {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const id = setTimeout(() => setDebounced(value), ms);
    return () => clearTimeout(id);
  }, [value, ms]);
  return debounced;
}

export function TransactionsPage() {
  const sources = useSources({ includeArchived: true });
  const categories = useCategories({ includeArchived: true });
  const [search, setSearch] = useState('');
  const [filters, setFilters] = useState<Omit<TransactionFilters, 'q'>>({});
  const q = useDebounced(search.trim(), 300);
  const list = useTransactions({ ...filters, q: q || undefined });
  const del = useDeleteTransaction();
  const createTransaction = useCreateTransaction();
  const createTransfer = useCreateTransfer();
  const exportCsv = useExportTransactions();
  const [editing, setEditing] = useState<Transaction | 'new' | null>(null);

  const sourceName = useMemo(
    () => new Map((sources.data ?? []).map((s) => [s.id, s.name])),
    [sources.data],
  );
  const categoryById = useMemo(
    () => new Map((categories.data ?? []).map((c) => [c.id, c])),
    [categories.data],
  );

  const items = useMemo(
    () => list.data?.pages.flatMap((p) => p.items) ?? [],
    [list.data],
  );
  const groups = useMemo(() => {
    const byDay = new Map<string, Transaction[]>();
    for (const tx of items)
      byDay.set(tx.date, [...(byDay.get(tx.date) ?? []), tx]);
    return [...byDay.entries()];
  }, [items]);
  const today = todayLocal();

  const sentinel = useRef<HTMLDivElement>(null);
  const { hasNextPage, isFetchingNextPage, fetchNextPage } = list;
  useEffect(() => {
    const node = sentinel.current;
    if (!node || !hasNextPage || typeof IntersectionObserver === 'undefined')
      return;
    const observer = new IntersectionObserver((entries) => {
      if (entries.some((e) => e.isIntersecting) && !isFetchingNextPage)
        void fetchNextPage();
    });
    observer.observe(node);
    return () => observer.disconnect();
  }, [hasNextPage, isFetchingNextPage, fetchNextPage]);

  async function restore(tx: Transaction) {
    try {
      if (tx.type === 'transfer' && tx.toSourceId) {
        await createTransfer.mutateAsync({
          fromSourceId: tx.sourceId,
          toSourceId: tx.toSourceId,
          amount: tx.amount,
          date: tx.date,
          note: tx.note,
        });
      } else if (
        (tx.type === 'expense' || tx.type === 'income') &&
        tx.categoryId
      ) {
        await createTransaction.mutateAsync({
          type: tx.type,
          amount: tx.amount,
          date: tx.date,
          sourceId: tx.sourceId,
          categoryId: tx.categoryId,
          incomeKind: tx.incomeKind,
          addsToBudget: tx.incomeKind === 'extra' ? tx.addsToBudget : undefined,
          note: tx.note,
        });
      } else {
        toast.error('This transaction cannot be restored');
        return;
      }
      toast.success('Transaction restored');
    } catch (error) {
      toast.error(errorMessage(error));
    }
  }

  async function remove(tx: Transaction) {
    try {
      await del.mutateAsync(tx.id);
      toast('Transaction deleted', {
        duration: 8000,
        action: { label: 'Undo', onClick: () => void restore(tx) },
      });
    } catch (error) {
      toast.error(errorMessage(error));
    }
  }

  async function exportFiltered() {
    try {
      const csv = await exportCsv.mutateAsync({
        ...filters,
        q: search.trim() || undefined,
      });
      downloadBlob(csv, 'kakeibo-transactions.csv');
    } catch (error) {
      toast.error(errorMessage(error));
    }
  }

  const hasFilters =
    !!q || Object.values(filters).some((v) => v !== undefined && v !== '');

  return (
    <>
      <PageHeader
        title="Transactions"
        actions={
          <>
            <Button asChild variant="outline">
              <Link to="/import">
                <Upload /> Import
              </Link>
            </Button>
            <Button
              variant="outline"
              disabled={exportCsv.isPending}
              onClick={() => void exportFiltered()}
            >
              <Download /> Export CSV
            </Button>
            <Button onClick={() => setEditing('new')} aria-keyshortcuts="N">
              <Plus /> Add transaction
            </Button>
          </>
        }
      />
      <form
        role="search"
        aria-label="Filter transactions"
        className="mb-6 grid gap-3 sm:grid-cols-2 lg:grid-cols-4"
        onSubmit={(e) => e.preventDefault()}
      >
        <Input
          type="search"
          aria-label="Search notes and categories"
          placeholder="Search notes and categories"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="sm:col-span-2"
        />
        <NativeSelect
          aria-label="Type"
          value={filters.type ?? ''}
          onChange={(e) =>
            setFilters({
              ...filters,
              type: (e.target.value || undefined) as TransactionFilters['type'],
            })
          }
        >
          <option value="">All types</option>
          <option value="expense">Expenses</option>
          <option value="income">Incomes</option>
          <option value="transfer">Transfers</option>
          <option value="adjustment">Adjustments</option>
        </NativeSelect>
        <NativeSelect
          aria-label="Source"
          value={filters.sourceId ?? ''}
          onChange={(e) =>
            setFilters({ ...filters, sourceId: e.target.value || undefined })
          }
        >
          <option value="">All sources</option>
          {sources.data?.map((s) => (
            <option key={s.id} value={s.id}>
              {s.name}
            </option>
          ))}
        </NativeSelect>
        <NativeSelect
          aria-label="Category"
          value={filters.categoryId ?? ''}
          onChange={(e) =>
            setFilters({ ...filters, categoryId: e.target.value || undefined })
          }
        >
          <option value="">All categories</option>
          {categories.data?.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </NativeSelect>
        <Input
          type="date"
          aria-label="From"
          value={filters.from ?? ''}
          onChange={(e) =>
            setFilters({ ...filters, from: e.target.value || undefined })
          }
        />
        <Input
          type="date"
          aria-label="To"
          value={filters.to ?? ''}
          onChange={(e) =>
            setFilters({ ...filters, to: e.target.value || undefined })
          }
        />
        {hasFilters ? (
          <Button
            variant="ghost"
            onClick={() => {
              setSearch('');
              setFilters({});
            }}
          >
            Clear filters
          </Button>
        ) : null}
      </form>

      {(filters.from || filters.to) && list.data?.pages[0]?.totals ? (
        <RangeTotal totals={list.data.pages[0].totals} />
      ) : null}
      {list.isError ? <FormError message={errorMessage(list.error)} /> : null}
      {list.isSuccess && items.length === 0 ? (
        <EmptyState
          title={hasFilters ? 'No transactions match' : 'No transactions yet'}
        >
          {hasFilters
            ? 'Try different filters.'
            : 'Add your first expense or income.'}
        </EmptyState>
      ) : null}

      <div className="grid grid-cols-1 gap-6">
        {groups.map(([date, txs], index) => (
          <section key={date} aria-label={dayHeading(date, today)}>
            <div className="mb-2 flex items-baseline justify-between gap-2 px-1 text-sm text-muted-foreground">
              <h2 className="font-medium">{dayHeading(date, today)}</h2>
              {/* The last day on a page may continue on the next one. */}
              {list.hasNextPage && index === groups.length - 1 ? null : (
                <DaySpent txs={txs} />
              )}
            </div>
            <ul className="divide-y rounded-xl border bg-card">
              {txs.map((tx) => {
                const category = tx.categoryId
                  ? categoryById.get(tx.categoryId)
                  : undefined;
                const amount = signedAmount(tx);
                const editable = tx.type !== 'adjustment';
                const kind =
                  tx.type === 'transfer'
                    ? 'Transfer'
                    : tx.type === 'adjustment'
                      ? 'Balance adjustment'
                      : (category?.name ?? 'Uncategorised');
                const title = tx.note || kind;
                return (
                  <li key={tx.id} className="flex items-center gap-2 px-4 py-3">
                    <button
                      type="button"
                      disabled={!editable}
                      onClick={() => setEditing(tx)}
                      className="flex min-w-0 flex-1 items-center gap-3 text-left disabled:cursor-default"
                    >
                      <span
                        aria-hidden
                        className="size-3 shrink-0 rounded-full bg-muted-foreground/40"
                        style={
                          category
                            ? { backgroundColor: category.color }
                            : undefined
                        }
                      />
                      <span className="min-w-0 flex-1">
                        <span className="block truncate font-medium">
                          {title}
                        </span>
                        <span className="flex flex-wrap items-center gap-x-1 text-xs text-muted-foreground">
                          {tx.note ? <span>{kind} · </span> : null}
                          {tx.type === 'transfer' ? (
                            <>
                              {sourceName.get(tx.sourceId)}{' '}
                              <ArrowRight className="size-3" />{' '}
                              {tx.toSourceId
                                ? sourceName.get(tx.toSourceId)
                                : ''}
                            </>
                          ) : (
                            sourceName.get(tx.sourceId)
                          )}
                        </span>
                      </span>
                      <span
                        className={`tabular shrink-0 font-medium ${amount.className}`}
                      >
                        {amount.text}
                      </span>
                    </button>
                    {editable ? (
                      <Button
                        variant="ghost"
                        size="icon"
                        aria-label={`Delete ${title} ${amount.text}`}
                        onClick={() => void remove(tx)}
                      >
                        <Trash2 />
                      </Button>
                    ) : null}
                  </li>
                );
              })}
            </ul>
          </section>
        ))}
      </div>

      {list.hasNextPage ? (
        <div ref={sentinel} className="mt-6 flex justify-center">
          <Button
            variant="outline"
            disabled={list.isFetchingNextPage}
            onClick={() => void list.fetchNextPage()}
          >
            {list.isFetchingNextPage ? 'Loading…' : 'Load more'}
          </Button>
        </div>
      ) : null}

      {editing ? (
        <TransactionDrawer
          open
          onOpenChange={(open) => !open && setEditing(null)}
          transaction={editing === 'new' ? undefined : editing}
        />
      ) : null}
    </>
  );
}

function RangeTotal({ totals }: { totals: Schemas['TransactionTotals'] }) {
  const spent = totals.spent.amountCents;
  const received = totals.received.amountCents;
  const net = received - spent;
  return (
    <p
      role="status"
      aria-label="Range total"
      className="mb-6 flex flex-wrap gap-x-4 gap-y-1 rounded-xl border bg-card px-4 py-3 text-sm"
    >
      {spent !== 0 ? (
        <span className="tabular">Spent {formatMoney(money(spent))}</span>
      ) : null}
      {received !== 0 ? (
        <span className="tabular">Received {formatMoney(money(received))}</span>
      ) : null}
      <span className={`tabular font-medium ${net > 0 ? 'text-success' : ''}`}>
        Net {net > 0 ? '+' : ''}
        {formatMoney(money(net))}
      </span>
    </p>
  );
}

function DaySpent({ txs }: { txs: Transaction[] }) {
  const cents = txs
    .filter((tx) => tx.type === 'expense')
    .reduce((sum, tx) => sum + tx.amount.amountCents, 0);
  if (cents === 0) return null;
  return <span className="tabular">Spent {formatMoney(money(cents))}</span>;
}
