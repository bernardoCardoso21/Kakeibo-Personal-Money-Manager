import type { Schemas } from '@kakeibo/api-client';
import {
  adjustFormSchema,
  formatMoney,
  money,
  sourceFormSchema,
  transferFormSchema,
  useAdjustSource,
  useArchiveSource,
  useCreateSource,
  useCreateTransfer,
  useSources,
} from '@kakeibo/shared';
import { useState } from 'react';
import { RefreshControl, ScrollView, Text, View } from 'react-native';
import { Button, Choice, Field, FormError, Section } from '@/components/form';
import { Card, ErrorState, Loading } from '@/components/ui';
import { errorMessage } from '@/lib/errors';
import { parseForm, type FieldErrors } from '@/lib/forms';

type Source = Schemas['Source'];
type Mode =
  | { type: 'list' }
  | { type: 'create' }
  | { type: 'transfer' }
  | { type: 'reconcile'; source: Source };

const KINDS = [
  { value: 'bank', label: 'Bank' },
  { value: 'marketplace', label: 'Marketplace' },
  { value: 'platform', label: 'Platform' },
  { value: 'cash', label: 'Cash' },
  { value: 'savings', label: 'Savings' },
] as const;

export function SourcesScreen({ today }: { today: string }) {
  const sources = useSources();
  const archive = useArchiveSource();
  const [mode, setMode] = useState<Mode>({ type: 'list' });
  const [actionError, setActionError] = useState<string | null>(null);

  if (sources.isPending) return <Loading />;
  if (sources.error)
    return (
      <ErrorState
        message={errorMessage(sources.error)}
        onRetry={() => void sources.refetch()}
      />
    );
  const items = sources.data;
  const back = () => setMode({ type: 'list' });

  if (mode.type === 'create') return <SourceForm onDone={back} />;
  if (mode.type === 'transfer')
    return <TransferForm sources={items} today={today} onDone={back} />;
  if (mode.type === 'reconcile')
    return <ReconcileForm source={mode.source} today={today} onDone={back} />;

  const total = items.reduce((sum, s) => sum + s.balance.amountCents, 0);

  return (
    <ScrollView
      contentContainerClassName="gap-3 p-4"
      refreshControl={
        <RefreshControl
          refreshing={sources.isRefetching}
          onRefresh={() => void sources.refetch()}
        />
      }
    >
      <Card>
        <Text className="text-sm text-zinc-500">Total across sources</Text>
        <Text className="text-xl font-semibold text-zinc-900 dark:text-zinc-50">
          {formatMoney(total)}
        </Text>
      </Card>
      <View className="flex-row gap-3">
        <View className="flex-1">
          <Button
            label="Add source"
            onPress={() => setMode({ type: 'create' })}
          />
        </View>
        <View className="flex-1">
          <Button
            label="Transfer"
            variant="secondary"
            onPress={() => setMode({ type: 'transfer' })}
          />
        </View>
      </View>
      <FormError message={actionError} />
      {items.map((s) => (
        <Card key={s.id}>
          <View className="flex-row items-center justify-between">
            <Text className="text-base font-semibold text-zinc-900 dark:text-zinc-50">
              {s.name}
            </Text>
            <Text className="text-base font-semibold text-zinc-900 dark:text-zinc-50">
              {formatMoney(s.balance)}
            </Text>
          </View>
          <View className="flex-row gap-2 pt-2">
            <View className="flex-1">
              <Button
                label="Reconcile"
                accessibilityLabel={`Reconcile ${s.name}`}
                variant="secondary"
                onPress={() => setMode({ type: 'reconcile', source: s })}
              />
            </View>
            <View className="flex-1">
              <Button
                label="Archive"
                accessibilityLabel={`Archive ${s.name}`}
                variant="danger"
                onPress={async () => {
                  setActionError(null);
                  try {
                    await archive.mutateAsync(s.id);
                  } catch (error) {
                    setActionError(errorMessage(error));
                  }
                }}
              />
            </View>
          </View>
        </Card>
      ))}
    </ScrollView>
  );
}

function FormShell({
  title,
  children,
  onCancel,
}: {
  title: string;
  children: React.ReactNode;
  onCancel: () => void;
}) {
  return (
    <ScrollView
      contentContainerClassName="gap-4 p-4"
      keyboardShouldPersistTaps="handled"
    >
      <Section title={title}>{children}</Section>
      <Button label="Cancel" variant="secondary" onPress={onCancel} />
    </ScrollView>
  );
}

function SourceForm({ onDone }: { onDone: () => void }) {
  const create = useCreateSource();
  const [name, setName] = useState('');
  const [kind, setKind] = useState<(typeof KINDS)[number]['value']>('bank');
  const [openingBalance, setOpeningBalance] = useState('');
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function save() {
    const parsed = parseForm(sourceFormSchema, { name, kind, openingBalance });
    if (parsed.errors) return setErrors(parsed.errors);
    setErrors({});
    setFormError(null);
    try {
      await create.mutateAsync({
        name: parsed.data.name,
        kind: parsed.data.kind,
        openingBalance: money(parsed.data.openingBalanceCents),
      });
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  }

  return (
    <FormShell title="New source" onCancel={onDone}>
      <Field
        label="Name"
        value={name}
        onChangeText={setName}
        error={errors.name}
      />
      <Choice
        label="Kind"
        options={[...KINDS]}
        value={kind}
        onChange={setKind}
        accessibilitySuffix=" kind"
      />
      <Field
        label="Opening balance"
        value={openingBalance}
        onChangeText={setOpeningBalance}
        keyboardType="numbers-and-punctuation"
        error={errors.openingBalance}
      />
      <FormError message={formError} />
      <Button
        label="Save"
        accessibilityLabel="Save source"
        disabled={create.isPending}
        onPress={() => void save()}
      />
    </FormShell>
  );
}

function TransferForm({
  sources,
  today,
  onDone,
}: {
  sources: Source[];
  today: string;
  onDone: () => void;
}) {
  const create = useCreateTransfer();
  const [fromSourceId, setFrom] = useState('');
  const [toSourceId, setTo] = useState('');
  const [amount, setAmount] = useState('');
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);
  const options = sources.map((s) => ({ value: s.id, label: s.name }));

  async function save() {
    const parsed = parseForm(transferFormSchema, {
      fromSourceId,
      toSourceId,
      amount,
      date: today,
    });
    if (parsed.errors) return setErrors(parsed.errors);
    setErrors({});
    setFormError(null);
    try {
      await create.mutateAsync({
        fromSourceId: parsed.data.fromSourceId,
        toSourceId: parsed.data.toSourceId,
        amount: money(parsed.data.amountCents),
        date: parsed.data.date,
        note: parsed.data.note,
      });
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  }

  return (
    <FormShell title="Transfer" onCancel={onDone}>
      <Choice
        label="From"
        options={options}
        value={fromSourceId}
        onChange={setFrom}
        accessibilityPrefix="From "
        error={errors.fromSourceId}
      />
      <Choice
        label="To"
        options={options}
        value={toSourceId}
        onChange={setTo}
        accessibilityPrefix="To "
        error={errors.toSourceId}
      />
      <Field
        label="Amount"
        value={amount}
        onChangeText={setAmount}
        keyboardType="decimal-pad"
        error={errors.amount}
      />
      <FormError message={formError} />
      <Button
        label="Save"
        accessibilityLabel="Save transfer"
        disabled={create.isPending}
        onPress={() => void save()}
      />
    </FormShell>
  );
}

function ReconcileForm({
  source,
  today,
  onDone,
}: {
  source: Source;
  today: string;
  onDone: () => void;
}) {
  const adjust = useAdjustSource();
  const [actualBalance, setActual] = useState('');
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function save() {
    const parsed = parseForm(adjustFormSchema, { actualBalance, date: today });
    if (parsed.errors) return setErrors(parsed.errors);
    setErrors({});
    setFormError(null);
    try {
      await adjust.mutateAsync({
        id: source.id,
        actualBalance: money(parsed.data.actualBalanceCents),
        date: parsed.data.date,
      });
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  }

  return (
    <FormShell title={`Reconcile ${source.name}`} onCancel={onDone}>
      <Text className="text-sm text-zinc-500">
        {`Recorded balance ${formatMoney(source.balance)}`}
      </Text>
      <Field
        label="Actual balance"
        value={actualBalance}
        onChangeText={setActual}
        keyboardType="numbers-and-punctuation"
        error={errors.actualBalance}
      />
      <FormError message={formError} />
      <Button
        label="Save"
        accessibilityLabel="Save reconcile"
        disabled={adjust.isPending}
        onPress={() => void save()}
      />
    </FormShell>
  );
}
