import type { Schemas } from '@kakeibo/api-client';
import {
  centsToInput,
  describeSchedule,
  formatMoney,
  isEnded,
  money,
  recurringFormSchema,
  useCategories,
  useCreateRecurringRule,
  useDeleteRecurringRule,
  usePauseRecurringRule,
  useRecurringRules,
  useResumeRecurringRule,
  useSources,
  useUpdateRecurringRule,
  WEEKDAYS,
} from '@kakeibo/shared';
import { useState } from 'react';
import { RefreshControl, ScrollView, Text, View } from 'react-native';
import { Button, Choice, Field, FormError, FormShell } from '@/components/form';
import { Card, ErrorState, Loading } from '@/components/ui';
import { errorMessage } from '@/lib/errors';
import { savedHaptic } from '@/lib/haptics';
import { parseForm, type FieldErrors } from '@/lib/forms';

type Rule = Schemas['RecurringRule'];
type Mode = { type: 'list' } | { type: 'form'; rule?: Rule };

export function RecurringScreen({ today }: { today: string }) {
  const rules = useRecurringRules();
  const pause = usePauseRecurringRule();
  const resume = useResumeRecurringRule();
  const remove = useDeleteRecurringRule();
  const [mode, setMode] = useState<Mode>({ type: 'list' });
  const [actionError, setActionError] = useState<string | null>(null);

  if (rules.isPending) return <Loading />;
  if (rules.error)
    return (
      <ErrorState
        message={errorMessage(rules.error)}
        onRetry={() => void rules.refetch()}
      />
    );
  if (mode.type === 'form')
    return (
      <RuleForm
        rule={mode.rule}
        today={today}
        onDone={() => setMode({ type: 'list' })}
      />
    );

  const run = (action: () => Promise<unknown>) => async () => {
    setActionError(null);
    try {
      await action();
    } catch (error) {
      setActionError(errorMessage(error));
    }
  };

  return (
    <ScrollView
      contentContainerClassName="gap-3 p-4"
      refreshControl={
        <RefreshControl
          refreshing={rules.isRefetching}
          onRefresh={() => void rules.refetch()}
        />
      }
    >
      <Button label="Add recurring" onPress={() => setMode({ type: 'form' })} />
      <FormError message={actionError} />
      {rules.data.length === 0 ? (
        <Text className="text-center text-base text-zinc-500">
          No recurring transactions yet
        </Text>
      ) : null}
      {rules.data.map((r) => {
        const name = r.note ?? (r.type === 'income' ? 'Income' : 'Expense');
        const ended = isEnded(r);
        return (
          <Card key={r.id}>
            <View className="flex-row items-center justify-between">
              <Text className="text-base font-semibold text-zinc-900 dark:text-zinc-50">
                {name}
              </Text>
              <Text
                className={`text-base font-semibold ${r.type === 'income' ? 'text-emerald-700 dark:text-emerald-400' : 'text-zinc-900 dark:text-zinc-50'}`}
              >
                {`${r.type === 'income' ? '+' : '-'}${formatMoney(r.amount)}`}
              </Text>
            </View>
            <Text className="text-sm text-zinc-500">{describeSchedule(r)}</Text>
            <Text className="text-sm text-zinc-500">
              {ended ? 'Ended' : `Next: ${r.nextRunDate}`}
            </Text>
            {r.paused ? (
              <Text className="text-sm text-amber-700 dark:text-amber-400">
                Paused
              </Text>
            ) : null}
            <View className="flex-row gap-2 pt-2">
              <View className="flex-1">
                <Button
                  label="Edit"
                  accessibilityLabel={`Edit ${name}`}
                  variant="secondary"
                  onPress={() => setMode({ type: 'form', rule: r })}
                />
              </View>
              <View className="flex-1">
                <Button
                  label={r.paused ? 'Resume' : 'Pause'}
                  accessibilityLabel={`${r.paused ? 'Resume' : 'Pause'} ${name}`}
                  variant="secondary"
                  onPress={run(() =>
                    r.paused
                      ? resume.mutateAsync(r.id)
                      : pause.mutateAsync(r.id),
                  )}
                />
              </View>
              <View className="flex-1">
                <Button
                  label="Delete"
                  accessibilityLabel={`Delete ${name}`}
                  variant="danger"
                  onPress={run(() => remove.mutateAsync(r.id))}
                />
              </View>
            </View>
          </Card>
        );
      })}
    </ScrollView>
  );
}

const TYPES = [
  { value: 'expense', label: 'Expense' },
  { value: 'income', label: 'Income' },
] as const;
const INCOME_KINDS = [
  { value: 'regular', label: 'Regular' },
  { value: 'extra', label: 'Extra' },
] as const;
const FREQUENCIES = [
  { value: 'daily', label: 'Daily' },
  { value: 'weekly', label: 'Weekly' },
  { value: 'monthly', label: 'Monthly' },
  { value: 'yearly', label: 'Yearly' },
] as const;

function RuleForm({
  rule,
  today,
  onDone,
}: {
  rule?: Rule;
  today: string;
  onDone: () => void;
}) {
  const create = useCreateRecurringRule();
  const update = useUpdateRecurringRule();
  const sources = useSources();
  const [type, setType] = useState<Rule['type']>(rule?.type ?? 'expense');
  const categories = useCategories({ kind: type });
  const [amount, setAmount] = useState(
    rule ? centsToInput(rule.amount.amountCents) : '',
  );
  const [sourceId, setSourceId] = useState(rule?.sourceId ?? '');
  const [categoryId, setCategoryId] = useState(rule?.categoryId ?? '');
  const [incomeKind, setIncomeKind] = useState<string>(rule?.incomeKind ?? '');
  const [frequency, setFrequency] = useState<Rule['frequency']>(
    rule?.frequency ?? 'monthly',
  );
  const [interval, setInterval] = useState(String(rule?.interval ?? 1));
  const [dayOfMonth, setDayOfMonth] = useState(
    rule?.dayOfMonth ? String(rule.dayOfMonth) : '',
  );
  const [weekday, setWeekday] = useState(
    rule?.weekday ? String(rule.weekday) : '',
  );
  const [endDate, setEndDate] = useState(rule?.endDate ?? '');
  const [note, setNote] = useState(rule?.note ?? '');
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function save() {
    const parsed = parseForm(recurringFormSchema, {
      type,
      amount,
      sourceId,
      categoryId,
      incomeKind,
      frequency,
      interval,
      dayOfMonth,
      weekday,
      startDate: rule?.startDate ?? today,
      endDate,
      note,
    });
    if (parsed.errors) return setErrors(parsed.errors);
    setErrors({});
    setFormError(null);
    const d = parsed.data;
    try {
      if (rule) {
        await update.mutateAsync({
          id: rule.id,
          amount: money(d.amountCents),
          sourceId: d.sourceId,
          categoryId: d.categoryId,
          incomeKind: d.incomeKind,
          note: d.note ?? null,
          frequency: d.frequency,
          interval: d.interval,
          dayOfMonth: d.dayOfMonth ?? null,
          weekday: d.weekday ?? null,
          endDate: d.endDate ?? null,
        });
      } else {
        await create.mutateAsync({
          type: d.type,
          amount: money(d.amountCents),
          sourceId: d.sourceId,
          categoryId: d.categoryId,
          incomeKind: d.incomeKind,
          note: d.note,
          frequency: d.frequency,
          interval: d.interval,
          dayOfMonth: d.dayOfMonth,
          weekday: d.weekday,
          startDate: d.startDate,
          endDate: d.endDate,
        });
      }
      savedHaptic();
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  }

  const loadError = sources.error ?? categories.error;
  if (loadError)
    return <ErrorState message={errorMessage(loadError)} onRetry={onDone} />;
  if (!sources.data || !categories.data) return <Loading />;

  return (
    <FormShell
      title={rule ? 'Edit recurring' : 'New recurring'}
      onCancel={onDone}
    >
      {rule ? null : (
        <Choice
          label="Type"
          options={[...TYPES]}
          value={type}
          onChange={(v) => {
            setType(v);
            setCategoryId('');
          }}
        />
      )}
      <Field
        label="Amount"
        value={amount}
        onChangeText={setAmount}
        keyboardType="decimal-pad"
        error={errors.amount}
      />
      <Choice
        label="Source"
        options={sources.data
          .filter((s) => !s.archivedAt)
          .map((s) => ({ value: s.id, label: s.name }))}
        value={sourceId}
        onChange={setSourceId}
        accessibilityPrefix="Source "
        error={errors.sourceId}
      />
      <Choice
        label="Category"
        options={categories.data.map((c) => ({ value: c.id, label: c.name }))}
        value={categoryId}
        onChange={setCategoryId}
        accessibilityPrefix="Category "
        error={errors.categoryId}
      />
      {type === 'income' ? (
        <Choice
          label="Income kind"
          options={[...INCOME_KINDS]}
          value={incomeKind}
          onChange={setIncomeKind}
          error={errors.incomeKind}
        />
      ) : null}
      <Choice
        label="Repeats"
        options={[...FREQUENCIES]}
        value={frequency}
        onChange={setFrequency}
      />
      <Field
        label="Every (interval)"
        value={interval}
        onChangeText={setInterval}
        keyboardType="numbers-and-punctuation"
        error={errors.interval}
      />
      {frequency === 'monthly' || frequency === 'yearly' ? (
        <Field
          label="Day of month"
          value={dayOfMonth}
          onChangeText={setDayOfMonth}
          keyboardType="numbers-and-punctuation"
          error={errors.dayOfMonth}
        />
      ) : null}
      {frequency === 'weekly' ? (
        <Choice
          label="Weekday"
          options={WEEKDAYS.map((w, i) => ({ value: String(i + 1), label: w }))}
          value={weekday}
          onChange={setWeekday}
          error={errors.weekday}
        />
      ) : null}
      <Field
        label="End date (YYYY-MM-DD, optional)"
        value={endDate}
        onChangeText={setEndDate}
        keyboardType="numbers-and-punctuation"
        error={errors.endDate}
      />
      <Field label="Note" value={note} onChangeText={setNote} />
      <FormError message={formError} />
      <Button
        label="Save"
        accessibilityLabel="Save recurring"
        disabled={create.isPending || update.isPending}
        onPress={() => void save()}
      />
    </FormShell>
  );
}
