import type { Schemas } from '@kakeibo/api-client';
import {
  addDays,
  centsToInput,
  dayHeading,
  queryKeys,
  useCategories,
  useCreateTransaction,
  useSources,
  useTransactions,
  useUpdateTransaction,
} from '@kakeibo/shared';
import Ionicons from '@expo/vector-icons/Ionicons';
import { useQueryClient } from '@tanstack/react-query';
import * as Haptics from 'expo-haptics';
import { useRef, useState } from 'react';
import {
  Alert,
  Pressable,
  ScrollView,
  Text,
  TextInput,
  View,
} from 'react-native';
import { ErrorState, Loading } from '@/components/ui';
import { errorMessage } from '@/lib/errors';
import {
  applyExpenseToDashboard,
  buildExpense,
  defaultSourceId,
  keypadReducer,
  rankCategories,
  recentWindow,
  type KeypadKey,
} from './logic';

const KEYS: KeypadKey[] = [
  '1',
  '2',
  '3',
  '4',
  '5',
  '6',
  '7',
  '8',
  '9',
  ',',
  '0',
  'back',
];

export function QuickAddForm({
  today,
  onSaved,
  transaction,
}: {
  today: string;
  onSaved: () => void;
  transaction?: Schemas['Transaction'];
}) {
  const categories = useCategories({ kind: 'expense' });
  const sources = useSources();
  const recent = useTransactions({
    ...recentWindow(today),
    type: 'expense',
    limit: 200,
  });
  const queryClient = useQueryClient();
  const create = useCreateTransaction();
  const update = useUpdateTransaction();

  const [amountText, setAmountText] = useState(
    transaction ? centsToInput(transaction.amount.amountCents) : '',
  );
  const [categoryId, setCategoryId] = useState<string | null>(
    transaction?.categoryId ?? null,
  );
  const [pickedSourceId, setSourceId] = useState<string | null>(
    transaction?.sourceId ?? null,
  );
  const [date, setDate] = useState(transaction?.date ?? today);
  const [note, setNote] = useState(transaction?.note ?? '');
  const [formError, setFormError] = useState<string | null>(null);
  const inFlight = useRef(false);

  const loadError = categories.error ?? sources.error;
  if (loadError) {
    return (
      <ErrorState
        message={errorMessage(loadError)}
        onRetry={() => {
          void categories.refetch();
          void sources.refetch();
        }}
      />
    );
  }

  if (!categories.data || !sources.data || recent.isPending) return <Loading />;

  const recentItems = recent.data?.pages[0]?.items ?? [];
  const chips = rankCategories(categories.data, recentItems);
  const activeSources = sources.data.filter((s) => !s.archivedAt);
  const sourceId = pickedSourceId ?? defaultSourceId(sources.data, recentItems);
  const draft = buildExpense({ amountText, categoryId, sourceId, date, note });
  const saving = create.isPending || update.isPending;

  async function save() {
    if (!draft || inFlight.current) return;
    inFlight.current = true;
    setFormError(null);
    if (!transaction) {
      saveOptimistically(draft);
      return;
    }
    try {
      await update.mutateAsync({
        id: transaction.id,
        amount: draft.amount,
        categoryId: draft.categoryId,
        sourceId: draft.sourceId,
        date: draft.date,
        note: draft.note ?? null,
      });
      void Haptics.notificationAsync(Haptics.NotificationFeedbackType.Success);
      onSaved();
    } catch (error) {
      setFormError(errorMessage(error));
    } finally {
      inFlight.current = false;
    }
  }

  function saveOptimistically(expense: NonNullable<typeof draft>) {
    const previous = queryClient.getQueryData<Schemas['Dashboard']>(
      queryKeys.dashboard,
    );
    if (previous) {
      queryClient.setQueryData(
        queryKeys.dashboard,
        applyExpenseToDashboard(
          previous,
          expense.amount.amountCents,
          expense.date,
        ),
      );
    }
    create
      .mutateAsync(expense)
      .then(() =>
        Haptics.notificationAsync(Haptics.NotificationFeedbackType.Success),
      )
      .catch((error: unknown) => {
        if (previous) queryClient.setQueryData(queryKeys.dashboard, previous);
        void Haptics.notificationAsync(Haptics.NotificationFeedbackType.Error);
        Alert.alert('Could not save the expense', errorMessage(error));
      });
    onSaved();
  }

  return (
    <View className="flex-1 bg-white dark:bg-zinc-950">
      <ScrollView
        contentContainerClassName="gap-4 p-4"
        keyboardShouldPersistTaps="handled"
      >
        <Text
          accessibilityLabel="Amount"
          className="text-center text-5xl font-bold text-zinc-900 dark:text-zinc-50"
        >
          {`${amountText || '0'} €`}
        </Text>

        <ChipGroup label="Category">
          {chips.map((c) => (
            <Chip
              key={c.id}
              label={c.name}
              color={c.color}
              checked={c.id === categoryId}
              onPress={() => setCategoryId(c.id)}
            />
          ))}
        </ChipGroup>

        <ChipGroup label="Source">
          {activeSources.map((s) => (
            <Chip
              key={s.id}
              label={s.name}
              checked={s.id === sourceId}
              onPress={() => setSourceId(s.id)}
            />
          ))}
        </ChipGroup>

        <View className="flex-row items-center justify-between">
          <IconButton
            label="Previous day"
            icon="chevron-back"
            onPress={() => setDate(addDays(date, -1))}
          />
          <Text className="text-base font-medium text-zinc-900 dark:text-zinc-50">
            {dayHeading(date, today)}
          </Text>
          <IconButton
            label="Next day"
            icon="chevron-forward"
            onPress={() => setDate(addDays(date, 1))}
          />
        </View>

        <TextInput
          accessibilityLabel="Note"
          placeholder="Note (optional)"
          placeholderTextColor="#a1a1aa"
          maxLength={500}
          value={note}
          onChangeText={setNote}
          className="rounded-lg border border-zinc-300 px-3 py-2 text-base text-zinc-900 dark:border-zinc-700 dark:text-zinc-100"
        />

        {formError ? (
          <Text
            role="alert"
            className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700 dark:bg-red-950 dark:text-red-300"
          >
            {formError}
          </Text>
        ) : null}
      </ScrollView>

      <View className="flex-row flex-wrap border-t border-zinc-200 dark:border-zinc-800">
        {KEYS.map((key) => (
          <Pressable
            key={key}
            role="button"
            accessibilityLabel={
              key === ','
                ? 'Decimal separator'
                : key === 'back'
                  ? 'Delete digit'
                  : key
            }
            onPress={() => setAmountText((t) => keypadReducer(t, key))}
            onLongPress={
              key === 'back'
                ? () => setAmountText((t) => keypadReducer(t, 'clear'))
                : undefined
            }
            className="h-14 w-1/3 items-center justify-center active:bg-zinc-100 dark:active:bg-zinc-900"
          >
            {key === 'back' ? (
              <Ionicons name="backspace-outline" size={26} color="#71717a" />
            ) : (
              <Text className="text-2xl text-zinc-900 dark:text-zinc-50">
                {key}
              </Text>
            )}
          </Pressable>
        ))}
      </View>
      <View className="p-4 pt-2">
        <Pressable
          role="button"
          accessibilityLabel="Save expense"
          accessibilityState={{ disabled: !draft || saving }}
          disabled={!draft || saving}
          onPress={save}
          className="items-center rounded-xl bg-emerald-600 py-4 active:opacity-80 disabled:opacity-40"
        >
          <Text className="text-lg font-semibold text-white">
            {saving ? 'Saving…' : 'Save'}
          </Text>
        </Pressable>
      </View>
    </View>
  );
}

function ChipGroup({
  label,
  children,
}: {
  label: string;
  children: React.ReactNode;
}) {
  return (
    <View className="gap-2">
      <Text className="text-sm font-medium text-zinc-500">{label}</Text>
      <View
        testID={`chips-${label}`}
        role="radiogroup"
        accessibilityLabel={label}
        className="flex-row flex-wrap gap-2"
      >
        {children}
      </View>
    </View>
  );
}

function Chip({
  label,
  color,
  checked,
  onPress,
}: {
  label: string;
  color?: string;
  checked: boolean;
  onPress: () => void;
}) {
  return (
    <Pressable
      role="radio"
      accessibilityLabel={label}
      accessibilityState={{ checked }}
      onPress={onPress}
      className={`flex-row items-center gap-2 rounded-full border px-3 py-2 ${
        checked
          ? 'border-emerald-600 bg-emerald-50 dark:bg-emerald-950'
          : 'border-zinc-300 dark:border-zinc-700'
      }`}
    >
      {color ? (
        <View
          className="h-2.5 w-2.5 rounded-full"
          style={{ backgroundColor: color }}
        />
      ) : null}
      <Text className="text-base text-zinc-900 dark:text-zinc-50">{label}</Text>
    </Pressable>
  );
}

function IconButton({
  label,
  icon,
  onPress,
}: {
  label: string;
  icon: keyof typeof Ionicons.glyphMap;
  onPress: () => void;
}) {
  return (
    <Pressable
      role="button"
      accessibilityLabel={label}
      onPress={onPress}
      className="h-11 w-11 items-center justify-center rounded-full active:bg-zinc-100 dark:active:bg-zinc-900"
    >
      <Ionicons name={icon} size={22} color="#71717a" />
    </Pressable>
  );
}
