import { zodResolver } from '@hookform/resolvers/zod';
import type { Schemas } from '@kakeibo/api-client';
import {
  centsToInput,
  money,
  todayLocal,
  transactionFormSchema,
  transferFormSchema,
  useCategories,
  useCreateTransaction,
  useCreateTransfer,
  useSources,
  useUpdateTransaction,
  type TransactionFormInput,
  type TransactionFormValues,
  type TransferFormInput,
  type TransferFormValues,
} from '@kakeibo/shared';
import { useEffect, useState } from 'react';
import { Controller, useForm, useWatch } from 'react-hook-form';
import { toast } from 'sonner';
import { errorMessage, FormActions, FormError } from '@/components/form';
import { Button } from '@/components/ui/button';
import {
  DialogDescription,
  DialogTitle,
  Dialog,
  SheetContent,
} from '@/components/ui/dialog';
import { Field } from '@/components/ui/field';
import { Input, NativeSelect, Textarea } from '@/components/ui/input';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { readLastUsed, writeLastUsed } from './lastUsed';

type Transaction = Schemas['Transaction'];
type Source = Schemas['Source'];
type Kind = 'expense' | 'income' | 'transfer';

export function TransactionDrawer({
  open,
  onOpenChange,
  transaction,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  transaction?: Transaction;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <SheetContent>
        <DialogTitle>
          {transaction ? 'Edit transaction' : 'New transaction'}
        </DialogTitle>
        <DialogDescription className="sr-only">
          Record an expense, an income or a transfer between sources.
        </DialogDescription>
        <DrawerBody
          transaction={transaction}
          onDone={() => onOpenChange(false)}
        />
      </SheetContent>
    </Dialog>
  );
}

function DrawerBody({
  transaction,
  onDone,
}: {
  transaction?: Transaction;
  onDone: () => void;
}) {
  const sources = useSources({ includeArchived: !!transaction });
  const [tab, setTab] = useState<Kind>('expense');
  const [switchedTab, setSwitchedTab] = useState(false);

  if (sources.isError)
    return <FormError message={errorMessage(sources.error)} />;
  if (!sources.data)
    return <p className="text-sm text-muted-foreground">Loading…</p>;

  if (transaction) {
    return transaction.type === 'transfer' ? (
      <TransferForm
        sources={sources.data}
        transaction={transaction}
        onDone={onDone}
      />
    ) : (
      <EntryForm
        type={transaction.type === 'income' ? 'income' : 'expense'}
        sources={sources.data}
        transaction={transaction}
        onDone={onDone}
      />
    );
  }

  return (
    <Tabs
      value={tab}
      onValueChange={(v) => {
        setTab(v as Kind);
        setSwitchedTab(true);
      }}
      className="grid gap-4"
    >
      <TabsList>
        <TabsTrigger value="expense">Expense</TabsTrigger>
        <TabsTrigger value="income">Income</TabsTrigger>
        <TabsTrigger value="transfer">Transfer</TabsTrigger>
      </TabsList>
      <TabsContent value="expense">
        <EntryForm
          type="expense"
          sources={sources.data}
          onDone={onDone}
          autoFocus={!switchedTab}
        />
      </TabsContent>
      <TabsContent value="income">
        <EntryForm type="income" sources={sources.data} onDone={onDone} />
      </TabsContent>
      <TabsContent value="transfer">
        <TransferForm sources={sources.data} onDone={onDone} />
      </TabsContent>
    </Tabs>
  );
}

function SourceOptions({ sources }: { sources: Source[] }) {
  return (
    <>
      <option value="">Choose a source</option>
      {sources.map((s) => (
        <option key={s.id} value={s.id}>
          {s.name}
        </option>
      ))}
    </>
  );
}

function EntryForm({
  type,
  sources,
  transaction,
  onDone,
  autoFocus = false,
}: {
  type: 'expense' | 'income';
  sources: Source[];
  transaction?: Transaction;
  onDone: () => void;
  autoFocus?: boolean;
}) {
  const categories = useCategories({
    kind: type,
    includeArchived: !!transaction,
  });
  const create = useCreateTransaction();
  const update = useUpdateTransaction();
  const [formError, setFormError] = useState<string | null>(null);
  const [lastUsed] = useState(() => (transaction ? {} : readLastUsed(type)));
  const {
    register,
    control,
    handleSubmit,
    getValues,
    setValue,
    formState: { errors, isSubmitting },
  } = useForm<TransactionFormInput, unknown, TransactionFormValues>({
    resolver: zodResolver(transactionFormSchema),
    defaultValues: {
      type,
      amount: transaction ? centsToInput(transaction.amount.amountCents) : '',
      date: transaction?.date ?? todayLocal(),
      sourceId:
        transaction?.sourceId ??
        sources.find((s) => s.id === lastUsed.sourceId)?.id ??
        '',
      categoryId: transaction?.categoryId ?? '',
      incomeKind: transaction?.incomeKind,
      addsToBudget: transaction ? transaction.addsToBudget : true,
      note: transaction?.note ?? '',
    },
  });
  const incomeKind = useWatch({ control, name: 'incomeKind' });

  // Categories load after the form, so the remembered one is filled in when they arrive.
  useEffect(() => {
    const remembered = categories.data?.find(
      (c) => c.id === lastUsed.categoryId,
    );
    if (remembered && getValues('categoryId') === '')
      setValue('categoryId', remembered.id);
  }, [categories.data, lastUsed.categoryId, getValues, setValue]);

  const submit = handleSubmit(async (values) => {
    setFormError(null);
    const amount = money(values.amountCents);
    const extra = values.incomeKind === 'extra';
    try {
      if (transaction) {
        await update.mutateAsync({
          id: transaction.id,
          amount,
          date: values.date,
          sourceId: values.sourceId,
          categoryId: values.categoryId,
          ...(type === 'income'
            ? {
                incomeKind: values.incomeKind,
                addsToBudget: values.addsToBudget,
              }
            : {}),
          note: values.note ?? null,
        });
      } else {
        await create.mutateAsync({
          type,
          amount,
          date: values.date,
          sourceId: values.sourceId,
          categoryId: values.categoryId,
          note: values.note,
          ...(type === 'income'
            ? {
                incomeKind: values.incomeKind,
                ...(extra ? { addsToBudget: values.addsToBudget } : {}),
              }
            : {}),
        });
        writeLastUsed(type, {
          sourceId: values.sourceId,
          categoryId: values.categoryId,
        });
      }
      toast.success(transaction ? 'Transaction updated' : 'Transaction saved');
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  });

  return (
    <form onSubmit={submit} noValidate className="grid gap-4">
      <input type="hidden" {...register('type')} />
      <Field
        label="Amount"
        htmlFor={`${type}-amount`}
        error={errors.amount?.message}
      >
        <Input
          id={`${type}-amount`}
          autoFocus={autoFocus}
          inputMode="decimal"
          autoComplete="off"
          placeholder="0,00"
          aria-invalid={!!errors.amount}
          {...register('amount')}
        />
      </Field>
      <Field label="Date" htmlFor={`${type}-date`} error={errors.date?.message}>
        <Input id={`${type}-date`} type="date" {...register('date')} />
      </Field>
      <Field
        label="Source"
        htmlFor={`${type}-source`}
        error={errors.sourceId?.message}
      >
        <Controller
          control={control}
          name="sourceId"
          render={({ field }) => (
            <NativeSelect id={`${type}-source`} {...field}>
              <SourceOptions sources={sources} />
            </NativeSelect>
          )}
        />
      </Field>
      <Field
        label="Category"
        htmlFor={`${type}-category`}
        error={errors.categoryId?.message}
      >
        <Controller
          control={control}
          name="categoryId"
          render={({ field }) => (
            <NativeSelect id={`${type}-category`} {...field}>
              <option value="">Choose a category</option>
              {categories.data?.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </NativeSelect>
          )}
        />
      </Field>
      {type === 'income' ? (
        <fieldset className="grid gap-2">
          <legend className="text-sm font-medium">Income type</legend>
          <div className="flex gap-4">
            <label className="flex items-center gap-2 text-sm">
              <input type="radio" value="regular" {...register('incomeKind')} />
              Regular
            </label>
            <label className="flex items-center gap-2 text-sm">
              <input type="radio" value="extra" {...register('incomeKind')} />
              Extra
            </label>
          </div>
          {errors.incomeKind ? (
            <p role="alert" className="text-xs text-destructive">
              {errors.incomeKind.message}
            </p>
          ) : null}
          {incomeKind === 'extra' ? (
            <label className="flex items-center gap-2 text-sm">
              <input type="checkbox" {...register('addsToBudget')} />
              Raises this month&apos;s budget
            </label>
          ) : null}
        </fieldset>
      ) : null}
      <Field label="Note" htmlFor={`${type}-note`} error={errors.note?.message}>
        <Textarea id={`${type}-note`} rows={2} {...register('note')} />
      </Field>
      <FormError message={formError} />
      <FormActions>
        <Button variant="ghost" onClick={onDone}>
          Cancel
        </Button>
        <Button type="submit" disabled={isSubmitting}>
          Save
        </Button>
      </FormActions>
    </form>
  );
}

function TransferForm({
  sources,
  transaction,
  onDone,
}: {
  sources: Source[];
  transaction?: Transaction;
  onDone: () => void;
}) {
  const create = useCreateTransfer();
  const update = useUpdateTransaction();
  const [formError, setFormError] = useState<string | null>(null);
  const {
    register,
    control,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<TransferFormInput, unknown, TransferFormValues>({
    resolver: zodResolver(transferFormSchema),
    defaultValues: {
      fromSourceId: transaction?.sourceId ?? '',
      toSourceId: transaction?.toSourceId ?? '',
      amount: transaction ? centsToInput(transaction.amount.amountCents) : '',
      date: transaction?.date ?? todayLocal(),
      note: transaction?.note ?? '',
    },
  });

  const submit = handleSubmit(async (values) => {
    setFormError(null);
    const amount = money(values.amountCents);
    try {
      if (transaction) {
        await update.mutateAsync({
          id: transaction.id,
          amount,
          date: values.date,
          sourceId: values.fromSourceId,
          toSourceId: values.toSourceId,
          note: values.note ?? null,
        });
      } else {
        await create.mutateAsync({
          fromSourceId: values.fromSourceId,
          toSourceId: values.toSourceId,
          amount,
          date: values.date,
          note: values.note,
        });
      }
      toast.success(transaction ? 'Transfer updated' : 'Transfer saved');
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  });

  return (
    <form onSubmit={submit} noValidate className="grid gap-4">
      <Field
        label="Amount"
        htmlFor="transfer-amount"
        error={errors.amount?.message}
      >
        <Input
          id="transfer-amount"
          inputMode="decimal"
          autoComplete="off"
          placeholder="0,00"
          aria-invalid={!!errors.amount}
          {...register('amount')}
        />
      </Field>
      <Field label="Date" htmlFor="transfer-date" error={errors.date?.message}>
        <Input id="transfer-date" type="date" {...register('date')} />
      </Field>
      <Field
        label="From"
        htmlFor="transfer-from"
        error={errors.fromSourceId?.message}
      >
        <Controller
          control={control}
          name="fromSourceId"
          render={({ field }) => (
            <NativeSelect id="transfer-from" {...field}>
              <SourceOptions sources={sources} />
            </NativeSelect>
          )}
        />
      </Field>
      <Field
        label="To"
        htmlFor="transfer-to"
        error={errors.toSourceId?.message}
      >
        <Controller
          control={control}
          name="toSourceId"
          render={({ field }) => (
            <NativeSelect id="transfer-to" {...field}>
              <SourceOptions sources={sources} />
            </NativeSelect>
          )}
        />
      </Field>
      <Field label="Note" htmlFor="transfer-note" error={errors.note?.message}>
        <Textarea id="transfer-note" rows={2} {...register('note')} />
      </Field>
      <FormError message={formError} />
      <FormActions>
        <Button variant="ghost" onClick={onDone}>
          Cancel
        </Button>
        <Button type="submit" disabled={isSubmitting}>
          Save
        </Button>
      </FormActions>
    </form>
  );
}
