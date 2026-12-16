import type { TransactionFilters } from '@kakeibo/shared';
import { isValidLocalDate, parseAmountToCents } from '@kakeibo/shared';
import { useState } from 'react';
import { View } from 'react-native';
import { Button, Choice, Field } from '@/components/form';
import type { FieldErrors } from '@/lib/forms';

interface Option {
  value: string;
  label: string;
}

export interface FilterDraft {
  q: string;
  categoryId: string;
  sourceId: string;
  from: string;
  to: string;
  min: string;
  max: string;
}

export const emptyDraft: FilterDraft = {
  q: '',
  categoryId: '',
  sourceId: '',
  from: '',
  to: '',
  min: '',
  max: '',
};

export function buildFilters(
  draft: FilterDraft,
):
  | { filters: TransactionFilters; errors?: undefined }
  | { errors: FieldErrors } {
  const errors: FieldErrors = {};
  const filters: TransactionFilters = {};
  const date = (key: 'from' | 'to') => {
    const v = draft[key].trim();
    if (!v) return;
    if (!isValidLocalDate(v)) errors[key] = 'Enter a valid date';
    else filters[key] = v;
  };
  const amount = (key: 'min' | 'max', out: 'minCents' | 'maxCents') => {
    const v = draft[key].trim();
    if (!v) return;
    const cents = parseAmountToCents(v);
    if (cents === null) errors[key] = 'Enter a valid amount, like 12,50';
    else filters[out] = cents;
  };
  date('from');
  date('to');
  amount('min', 'minCents');
  amount('max', 'maxCents');
  if (Object.keys(errors).length) return { errors };
  if (draft.q.trim()) filters.q = draft.q.trim();
  if (draft.categoryId) filters.categoryId = draft.categoryId;
  if (draft.sourceId) filters.sourceId = draft.sourceId;
  return { filters };
}

export function FilterPanel({
  initial,
  categories,
  sources,
  onApply,
  onClear,
}: {
  initial: FilterDraft;
  categories: Option[];
  sources: Option[];
  onApply: (draft: FilterDraft, filters: TransactionFilters) => void;
  onClear: () => void;
}) {
  const [draft, setDraft] = useState(initial);
  const [errors, setErrors] = useState<FieldErrors>({});
  const set = (key: keyof FilterDraft) => (value: string) =>
    setDraft((d) => ({ ...d, [key]: value }));

  return (
    <View className="gap-3 border-b border-zinc-200 p-4 dark:border-zinc-800">
      <Field label="Search" value={draft.q} onChangeText={set('q')} />
      <Choice
        label="Category"
        options={categories}
        value={draft.categoryId}
        onChange={(v) => set('categoryId')(draft.categoryId === v ? '' : v)}
        accessibilityPrefix="Category "
      />
      <Choice
        label="Source"
        options={sources}
        value={draft.sourceId}
        onChange={(v) => set('sourceId')(draft.sourceId === v ? '' : v)}
        accessibilityPrefix="Source "
      />
      <Field
        label="From (YYYY-MM-DD)"
        value={draft.from}
        onChangeText={set('from')}
        keyboardType="numbers-and-punctuation"
        error={errors.from}
      />
      <Field
        label="To (YYYY-MM-DD)"
        value={draft.to}
        onChangeText={set('to')}
        keyboardType="numbers-and-punctuation"
        error={errors.to}
      />
      <Field
        label="Min amount"
        value={draft.min}
        onChangeText={set('min')}
        keyboardType="decimal-pad"
        error={errors.min}
      />
      <Field
        label="Max amount"
        value={draft.max}
        onChangeText={set('max')}
        keyboardType="decimal-pad"
        error={errors.max}
      />
      <Button
        label="Apply filters"
        onPress={() => {
          const built = buildFilters(draft);
          if (built.errors) return setErrors(built.errors);
          setErrors({});
          onApply(draft, built.filters);
        }}
      />
      <Button label="Clear filters" variant="secondary" onPress={onClear} />
    </View>
  );
}
