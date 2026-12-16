import type { Schemas } from '@kakeibo/api-client';
import {
  useCategories,
  useCreateTransaction,
  useCreateTransfer,
  useDeleteTransaction,
  useSources,
  useTransactions,
  type TransactionFilters,
} from '@kakeibo/shared';
import { useEffect, useMemo, useRef, useState } from 'react';
import { Pressable, SectionList, Text, View } from 'react-native';
import ReanimatedSwipeable from 'react-native-gesture-handler/ReanimatedSwipeable';
import { Button } from '@/components/form';
import { ErrorState, Loading } from '@/components/ui';
import { emptyDraft, FilterPanel, type FilterDraft } from './FilterPanel';
import { errorMessage } from '@/lib/errors';
import { groupByDay, restoreRequest, signedAmount } from './logic';

type Transaction = Schemas['Transaction'];

const TYPE_LABEL: Record<Schemas['TransactionType'], string> = {
  expense: 'Expense',
  income: 'Income',
  transfer: 'Transfer',
  adjustment: 'Adjustment',
};

const UNDO_MS = 8000;

export function TransactionsList({
  today,
  onEdit,
}: {
  today: string;
  onEdit: (id: string) => void;
}) {
  const [filters, setFilters] = useState<TransactionFilters>({});
  const [draft, setDraft] = useState<FilterDraft>(emptyDraft);
  const [panelOpen, setPanelOpen] = useState(false);
  const list = useTransactions(filters);
  const categories = useCategories({ includeArchived: true });
  const sources = useSources({ includeArchived: true });
  const del = useDeleteTransaction();
  const createTransaction = useCreateTransaction();
  const createTransfer = useCreateTransfer();
  const [notice, setNotice] = useState<{
    text: string;
    undo?: Transaction;
  } | null>(null);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);

  useEffect(() => () => clearTimeout(timer.current), []);

  function show(text: string, undo?: Transaction) {
    clearTimeout(timer.current);
    setNotice({ text, undo });
    timer.current = setTimeout(() => setNotice(null), UNDO_MS);
  }

  const names = useMemo(() => {
    const map = new Map<string, string>();
    for (const c of categories.data ?? []) map.set(c.id, c.name);
    for (const s of sources.data ?? []) map.set(s.id, s.name);
    return map;
  }, [categories.data, sources.data]);

  const sections = useMemo(
    () => groupByDay(list.data?.pages.flatMap((p) => p.items) ?? [], today),
    [list.data, today],
  );

  async function remove(tx: Transaction) {
    try {
      await del.mutateAsync(tx.id);
      show('Transaction deleted', restoreRequest(tx) ? tx : undefined);
    } catch (error) {
      show(errorMessage(error));
    }
  }

  async function restore(tx: Transaction) {
    const request = restoreRequest(tx);
    if (!request) return;
    try {
      if (request.kind === 'transfer')
        await createTransfer.mutateAsync(request.body);
      else await createTransaction.mutateAsync(request.body);
      show('Transaction restored');
    } catch (error) {
      show(errorMessage(error));
    }
  }

  const filtered = Object.keys(filters).length > 0;
  const header = (
    <>
      <View className="px-4 pt-3">
        <Button
          label={filtered ? 'Filters (on)' : 'Filters'}
          accessibilityLabel="Filters"
          variant="secondary"
          onPress={() => setPanelOpen((open) => !open)}
        />
      </View>
      {panelOpen ? (
        <FilterPanel
          initial={draft}
          categories={(categories.data ?? []).map((c) => ({
            value: c.id,
            label: c.name,
          }))}
          sources={(sources.data ?? []).map((s) => ({
            value: s.id,
            label: s.name,
          }))}
          onApply={(d, f) => {
            setDraft(d);
            setFilters(f);
            setPanelOpen(false);
          }}
          onClear={() => {
            setDraft(emptyDraft);
            setFilters({});
            setPanelOpen(false);
          }}
        />
      ) : null}
    </>
  );

  if (list.isPending)
    return (
      <View className="flex-1">
        {header}
        <Loading />
      </View>
    );
  if (list.error) {
    return (
      <View className="flex-1">
        {header}
        <ErrorState
          message={errorMessage(list.error)}
          onRetry={() => void list.refetch()}
        />
      </View>
    );
  }

  return (
    <View className="flex-1">
      {header}
      <SectionList
        sections={sections}
        keyExtractor={(tx) => tx.id}
        refreshing={list.isRefetching && !list.isFetchingNextPage}
        onRefresh={() => void list.refetch()}
        onEndReached={() => {
          if (list.hasNextPage && !list.isFetchingNextPage)
            void list.fetchNextPage();
        }}
        stickySectionHeadersEnabled
        renderSectionHeader={({ section }) => (
          <Text
            role="heading"
            className="bg-zinc-50 px-4 py-2 text-sm font-semibold text-zinc-500 dark:bg-zinc-950"
          >
            {section.title}
          </Text>
        )}
        renderItem={({ item }) => (
          <Row
            tx={item}
            title={
              (item.categoryId && names.get(item.categoryId)) ||
              TYPE_LABEL[item.type]
            }
            subtitle={[names.get(item.sourceId), item.note]
              .filter(Boolean)
              .join(' · ')}
            onEdit={
              item.type === 'adjustment' ? undefined : () => onEdit(item.id)
            }
            onDelete={() => void remove(item)}
          />
        )}
        ListEmptyComponent={
          <Text className="p-8 text-center text-base text-zinc-500">
            No transactions yet
          </Text>
        }
      />
      {notice ? (
        <View className="absolute bottom-4 left-4 right-4 flex-row items-center justify-between rounded-xl bg-zinc-900 px-4 py-3 dark:bg-zinc-100">
          <Text className="text-base text-white dark:text-zinc-900">
            {notice.text}
          </Text>
          {notice.undo ? (
            <Pressable
              role="button"
              accessibilityLabel="Undo"
              onPress={() => {
                const tx = notice.undo;
                setNotice(null);
                if (tx) void restore(tx);
              }}
              className="px-2 py-1"
            >
              <Text className="text-base font-semibold text-emerald-400 dark:text-emerald-700">
                Undo
              </Text>
            </Pressable>
          ) : null}
        </View>
      ) : null}
    </View>
  );
}

function Row({
  tx,
  title,
  subtitle,
  onEdit,
  onDelete,
}: {
  tx: Transaction;
  title: string;
  subtitle: string;
  onEdit?: () => void;
  onDelete: () => void;
}) {
  const actions = [
    ...(onEdit ? [{ name: 'edit', label: 'Edit' }] : []),
    { name: 'delete', label: 'Delete' },
  ];
  return (
    <ReanimatedSwipeable
      friction={2}
      rightThreshold={40}
      renderRightActions={(_progress, _translation, swipeable) => (
        <View className="flex-row">
          {onEdit ? (
            <Pressable
              onPress={() => {
                swipeable.close();
                onEdit();
              }}
              className="w-20 items-center justify-center bg-zinc-500"
            >
              <Text className="font-semibold text-white">Edit</Text>
            </Pressable>
          ) : null}
          <Pressable
            onPress={() => {
              swipeable.close();
              onDelete();
            }}
            className="w-20 items-center justify-center bg-red-600"
          >
            <Text className="font-semibold text-white">Delete</Text>
          </Pressable>
        </View>
      )}
    >
      <View
        testID={`tx-${tx.id}`}
        accessible
        accessibilityLabel={`${title}, ${signedAmount(tx)}${subtitle ? `, ${subtitle}` : ''}`}
        accessibilityActions={actions}
        onAccessibilityAction={({ nativeEvent }) => {
          if (nativeEvent.actionName === 'edit') onEdit?.();
          if (nativeEvent.actionName === 'delete') onDelete();
        }}
        className="flex-row items-center justify-between bg-white px-4 py-3 dark:bg-zinc-900"
      >
        <View className="flex-1 pr-3">
          <Text className="text-base text-zinc-900 dark:text-zinc-50">
            {title}
          </Text>
          {subtitle ? (
            <Text numberOfLines={1} className="text-sm text-zinc-500">
              {subtitle}
            </Text>
          ) : null}
        </View>
        <Text
          className={`text-base font-semibold ${
            tx.type === 'income'
              ? 'text-emerald-700 dark:text-emerald-400'
              : 'text-zinc-900 dark:text-zinc-50'
          }`}
        >
          {signedAmount(tx)}
        </Text>
      </View>
    </ReanimatedSwipeable>
  );
}
