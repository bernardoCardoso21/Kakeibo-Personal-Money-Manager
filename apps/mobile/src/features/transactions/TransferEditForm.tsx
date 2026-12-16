import type { Schemas } from '@kakeibo/api-client';
import {
  centsToInput,
  money,
  transferFormSchema,
  useSources,
  useUpdateTransaction,
} from '@kakeibo/shared';
import { useState } from 'react';
import { Button, Choice, Field, FormError, FormShell } from '@/components/form';
import { ErrorState, Loading } from '@/components/ui';
import { errorMessage } from '@/lib/errors';
import { savedHaptic } from '@/lib/haptics';
import { parseForm, type FieldErrors } from '@/lib/forms';

export function TransferEditForm({
  transaction,
  onSaved,
}: {
  today: string;
  transaction: Schemas['Transaction'];
  onSaved: () => void;
}) {
  const sources = useSources();
  const update = useUpdateTransaction();
  const [from, setFrom] = useState(transaction.sourceId);
  const [to, setTo] = useState(transaction.toSourceId ?? '');
  const [amount, setAmount] = useState(
    centsToInput(transaction.amount.amountCents),
  );
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  if (sources.error)
    return (
      <ErrorState
        message={errorMessage(sources.error)}
        onRetry={() => void sources.refetch()}
      />
    );
  if (!sources.data) return <Loading />;
  const options = sources.data.map((s) => ({ value: s.id, label: s.name }));

  async function save() {
    const parsed = parseForm(transferFormSchema, {
      fromSourceId: from,
      toSourceId: to,
      amount,
      date: transaction.date,
      note: transaction.note,
    });
    if (parsed.errors) return setErrors(parsed.errors);
    setErrors({});
    setFormError(null);
    try {
      await update.mutateAsync({
        id: transaction.id,
        amount: money(parsed.data.amountCents),
        sourceId: parsed.data.fromSourceId,
        toSourceId: parsed.data.toSourceId,
      });
      savedHaptic();
      onSaved();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  }

  return (
    <FormShell title="Edit transfer">
      <Choice
        label="From"
        options={options}
        value={from}
        onChange={setFrom}
        accessibilityPrefix="From "
        error={errors.fromSourceId}
      />
      <Choice
        label="To"
        options={options}
        value={to}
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
        disabled={update.isPending}
        onPress={() => void save()}
      />
    </FormShell>
  );
}
