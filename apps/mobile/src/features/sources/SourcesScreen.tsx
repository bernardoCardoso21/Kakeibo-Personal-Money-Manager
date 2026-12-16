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
  centsToInput,
  useSources,
  useUnarchiveSource,
  useUpdateSource,
} from '@kakeibo/shared';
import { useState } from 'react';
import { RefreshControl, ScrollView, Text, View } from 'react-native';
import { Button, Choice, Field, FormError, FormShell } from '@/components/form';
import { Card, ErrorState, Loading } from '@/components/ui';
import { errorMessage } from '@/lib/errors';
import { savedHaptic } from '@/lib/haptics';
import { parseForm, type FieldErrors } from '@/lib/forms';

type Source = Schemas['Source'];
type Mode =
  | { type: 'list' }
  | { type: 'create' }
  | { type: 'edit'; source: Source }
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
  const [showArchived, setShowArchived] = useState(false);
  const sources = useSources({ includeArchived: showArchived });
  const archive = useArchiveSource();
  const unarchive = useUnarchiveSource();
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
  if (mode.type === 'edit')
    return <SourceForm source={mode.source} onDone={back} />;
  if (mode.type === 'transfer')
    return <TransferForm sources={items} today={today} onDone={back} />;
  if (mode.type === 'reconcile')
    return <ReconcileForm source={mode.source} today={today} onDone={back} />;

  const total = items
    .filter((s) => !s.archivedAt)
    .reduce((sum, s) => sum + s.balance.amountCents, 0);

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
      <Button
        label={showArchived ? 'Hide archived' : 'Show archived'}
        variant="secondary"
        onPress={() => setShowArchived((v) => !v)}
      />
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
            {s.archivedAt ? (
              <View className="flex-1">
                <Button
                  label="Restore"
                  accessibilityLabel={`Restore ${s.name}`}
                  variant="secondary"
                  onPress={async () => {
                    setActionError(null);
                    try {
                      await unarchive.mutateAsync(s.id);
                    } catch (error) {
                      setActionError(errorMessage(error));
                    }
                  }}
                />
              </View>
            ) : (
              <>
                <View className="flex-1">
                  <Button
                    label="Edit"
                    accessibilityLabel={`Edit ${s.name}`}
                    variant="secondary"
                    onPress={() => setMode({ type: 'edit', source: s })}
                  />
                </View>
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
              </>
            )}
          </View>
        </Card>
      ))}
    </ScrollView>
  );
}

function SourceForm({
  source,
  onDone,
}: {
  source?: Source;
  onDone: () => void;
}) {
  const create = useCreateSource();
  const update = useUpdateSource();
  const [name, setName] = useState(source?.name ?? '');
  const [kind, setKind] = useState<(typeof KINDS)[number]['value']>(
    source?.kind ?? 'bank',
  );
  const [openingBalance, setOpeningBalance] = useState(
    source ? centsToInput(source.openingBalance.amountCents) : '',
  );
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function save() {
    const parsed = parseForm(sourceFormSchema, { name, kind, openingBalance });
    if (parsed.errors) return setErrors(parsed.errors);
    setErrors({});
    setFormError(null);
    try {
      const body = {
        name: parsed.data.name,
        kind: parsed.data.kind,
        openingBalance: money(parsed.data.openingBalanceCents),
      };
      if (source) await update.mutateAsync({ id: source.id, ...body });
      else await create.mutateAsync(body);
      savedHaptic();
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  }

  return (
    <FormShell title={source ? 'Edit source' : 'New source'} onCancel={onDone}>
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
        disabled={create.isPending || update.isPending}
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
  const [note, setNote] = useState('');
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);
  const options = sources.map((s) => ({ value: s.id, label: s.name }));

  async function save() {
    const parsed = parseForm(transferFormSchema, {
      fromSourceId,
      toSourceId,
      amount,
      date: today,
      note,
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
      savedHaptic();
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
      <Field label="Note" value={note} onChangeText={setNote} />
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
      savedHaptic();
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
