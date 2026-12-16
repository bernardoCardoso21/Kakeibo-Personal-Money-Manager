import type { Schemas } from '@kakeibo/api-client';
import {
  centsToInput,
  money,
  transactionFormSchema,
  useCategories,
  useCreateTransaction,
  useSources,
  useUpdateTransaction,
} from '@kakeibo/shared';
import { useState } from 'react';
import { Button, Choice, Field, FormError, FormShell } from '@/components/form';
import { ErrorState, Loading } from '@/components/ui';
import { errorMessage } from '@/lib/errors';
import { savedHaptic } from '@/lib/haptics';
import { parseForm, type FieldErrors } from '@/lib/forms';

type Transaction = Schemas['Transaction'];

export function IncomeForm({
  today,
  transaction,
  onSaved,
}: {
  today: string;
  transaction?: Transaction;
  onSaved: () => void;
}) {
  const sources = useSources();
  const categories = useCategories({ kind: 'income' });
  const create = useCreateTransaction();
  const update = useUpdateTransaction();
  const [amount, setAmount] = useState(
    transaction ? centsToInput(transaction.amount.amountCents) : '',
  );
  const [sourceId, setSourceId] = useState(transaction?.sourceId ?? '');
  const [categoryId, setCategoryId] = useState(transaction?.categoryId ?? '');
  const [incomeKind, setIncomeKind] = useState<string>(
    transaction?.incomeKind ?? '',
  );
  const [addsToBudget, setAddsToBudget] = useState(
    transaction ? transaction.addsToBudget : true,
  );
  const [date, setDate] = useState(transaction?.date ?? today);
  const [note, setNote] = useState(transaction?.note ?? '');
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  const loadError = sources.error ?? categories.error;
  if (loadError)
    return (
      <ErrorState
        message={errorMessage(loadError)}
        onRetry={() => {
          void sources.refetch();
          void categories.refetch();
        }}
      />
    );
  if (!sources.data || !categories.data) return <Loading />;

  async function save() {
    const parsed = parseForm(transactionFormSchema, {
      type: 'income',
      amount,
      date,
      sourceId,
      categoryId,
      incomeKind,
      addsToBudget,
      note,
    });
    if (parsed.errors) return setErrors(parsed.errors);
    setErrors({});
    setFormError(null);
    const d = parsed.data;
    try {
      if (transaction) {
        await update.mutateAsync({
          id: transaction.id,
          amount: money(d.amountCents),
          date: d.date,
          sourceId: d.sourceId,
          categoryId: d.categoryId,
          incomeKind: d.incomeKind,
          addsToBudget: d.addsToBudget,
          note: d.note ?? null,
        });
      } else {
        await create.mutateAsync({
          type: 'income',
          amount: money(d.amountCents),
          date: d.date,
          sourceId: d.sourceId,
          categoryId: d.categoryId,
          incomeKind: d.incomeKind,
          addsToBudget: d.addsToBudget,
          note: d.note,
        });
      }
      savedHaptic();
      onSaved();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  }

  return (
    <FormShell title={transaction ? 'Edit income' : 'New income'}>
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
      <Choice
        label="Income kind"
        options={[
          { value: 'regular', label: 'Regular' },
          { value: 'extra', label: 'Extra' },
        ]}
        value={incomeKind}
        onChange={setIncomeKind}
        error={errors.incomeKind}
      />
      {incomeKind === 'extra' ? (
        <Choice
          label="Budget"
          options={[
            { value: 'yes', label: 'Add to budget' },
            { value: 'no', label: "Don't add to budget" },
          ]}
          value={addsToBudget ? 'yes' : 'no'}
          onChange={(v) => setAddsToBudget(v === 'yes')}
        />
      ) : null}
      <Field
        label="Date (YYYY-MM-DD)"
        value={date}
        onChangeText={setDate}
        keyboardType="numbers-and-punctuation"
        error={errors.date}
      />
      <Field label="Note" value={note} onChangeText={setNote} />
      <FormError message={formError} />
      <Button
        label="Save"
        accessibilityLabel="Save income"
        disabled={create.isPending || update.isPending}
        onPress={() => void save()}
      />
    </FormShell>
  );
}
