import { zodResolver } from '@hookform/resolvers/zod';
import type { Schemas } from '@kakeibo/api-client';
import {
  centsToInput,
  money,
  sourceFormSchema,
  useCreateSource,
  useUpdateSource,
  type SourceFormInput,
  type SourceFormValues,
} from '@kakeibo/shared';
import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { toast } from 'sonner';
import { errorMessage, FormActions, FormError } from '@/components/form';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogTitle,
} from '@/components/ui/dialog';
import { Field } from '@/components/ui/field';
import { Input, NativeSelect } from '@/components/ui/input';

export const SOURCE_KINDS: Array<{
  value: Schemas['SourceKind'];
  label: string;
}> = [
  { value: 'bank', label: 'Bank account' },
  { value: 'marketplace', label: 'Marketplace' },
  { value: 'platform', label: 'Platform' },
  { value: 'cash', label: 'Cash' },
  { value: 'savings', label: 'Savings' },
];

const DEFAULT_COLOR = '#0f766e';

export function SourceDialog({
  open,
  onOpenChange,
  source,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  source?: Schemas['Source'];
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogTitle>{source ? 'Edit source' : 'New source'}</DialogTitle>
        <DialogDescription>
          {source
            ? 'Changing the opening balance changes the computed balance.'
            : 'A place where your money lives: a bank, a marketplace, cash.'}
        </DialogDescription>
        <SourceForm source={source} onDone={() => onOpenChange(false)} />
      </DialogContent>
    </Dialog>
  );
}

function SourceForm({
  source,
  onDone,
}: {
  source?: Schemas['Source'];
  onDone: () => void;
}) {
  const create = useCreateSource();
  const update = useUpdateSource();
  const [formError, setFormError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<SourceFormInput, unknown, SourceFormValues>({
    resolver: zodResolver(sourceFormSchema),
    defaultValues: {
      name: source?.name ?? '',
      kind: source?.kind ?? 'bank',
      openingBalance: source
        ? centsToInput(source.openingBalance.amountCents)
        : '',
      color: source?.color ?? DEFAULT_COLOR,
    },
  });

  const submit = handleSubmit(async (values) => {
    setFormError(null);
    const body = {
      name: values.name,
      kind: values.kind,
      openingBalance: money(values.openingBalanceCents),
      color: values.color,
    };
    try {
      if (source) await update.mutateAsync({ id: source.id, ...body });
      else await create.mutateAsync(body);
      toast.success(source ? 'Source updated' : 'Source created');
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  });

  return (
    <form onSubmit={submit} noValidate className="grid gap-4">
      <Field label="Name" htmlFor="source-name" error={errors.name?.message}>
        <Input
          id="source-name"
          aria-invalid={!!errors.name}
          {...register('name')}
        />
      </Field>
      <Field label="Kind" htmlFor="source-kind" error={errors.kind?.message}>
        <NativeSelect id="source-kind" {...register('kind')}>
          {SOURCE_KINDS.map((k) => (
            <option key={k.value} value={k.value}>
              {k.label}
            </option>
          ))}
        </NativeSelect>
      </Field>
      <Field
        label="Opening balance"
        htmlFor="source-opening"
        error={errors.openingBalance?.message}
        hint="Leave empty for 0,00. Use the balance at the moment you start tracking."
      >
        <Input
          id="source-opening"
          inputMode="decimal"
          autoComplete="off"
          placeholder="0,00"
          aria-invalid={!!errors.openingBalance}
          {...register('openingBalance')}
        />
      </Field>
      <Field
        label="Colour"
        htmlFor="source-color"
        error={errors.color?.message}
      >
        <Input
          id="source-color"
          type="color"
          className="w-20 p-1"
          {...register('color')}
        />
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
