import type { Schemas } from '@kakeibo/api-client';
import {
  categoryFormSchema,
  useArchiveCategory,
  useCategories,
  useCreateCategory,
  useUpdateCategory,
} from '@kakeibo/shared';
import { useState } from 'react';
import { RefreshControl, ScrollView, Text, View } from 'react-native';
import { Button, Choice, Field, FormError, FormShell } from '@/components/form';
import { Card, ErrorState, Loading } from '@/components/ui';
import { errorMessage } from '@/lib/errors';
import { savedHaptic } from '@/lib/haptics';
import { parseForm, type FieldErrors } from '@/lib/forms';

type Category = Schemas['Category'];
type Mode = { type: 'list' } | { type: 'form'; category?: Category };

const COLORS = [
  { value: '#16a34a', label: 'Green' },
  { value: '#2563eb', label: 'Blue' },
  { value: '#9333ea', label: 'Purple' },
  { value: '#db2777', label: 'Pink' },
  { value: '#ea580c', label: 'Orange' },
  { value: '#0d9488', label: 'Teal' },
] as const;

export function CategoriesScreen() {
  const categories = useCategories();
  const archive = useArchiveCategory();
  const [mode, setMode] = useState<Mode>({ type: 'list' });
  const [actionError, setActionError] = useState<string | null>(null);

  if (categories.isPending) return <Loading />;
  if (categories.error)
    return (
      <ErrorState
        message={errorMessage(categories.error)}
        onRetry={() => void categories.refetch()}
      />
    );
  if (mode.type === 'form')
    return (
      <CategoryForm
        category={mode.category}
        onDone={() => setMode({ type: 'list' })}
      />
    );

  const groups: Array<[string, Category[]]> = [
    ['Expense categories', categories.data.filter((c) => c.kind === 'expense')],
    ['Income categories', categories.data.filter((c) => c.kind === 'income')],
  ];

  return (
    <ScrollView
      contentContainerClassName="gap-3 p-4"
      refreshControl={
        <RefreshControl
          refreshing={categories.isRefetching}
          onRefresh={() => void categories.refetch()}
        />
      }
    >
      <Button label="Add category" onPress={() => setMode({ type: 'form' })} />
      <FormError message={actionError} />
      {groups.map(([title, items]) => (
        <Card key={title}>
          <Text className="pb-1 text-sm text-zinc-500">{title}</Text>
          {items.map((c) => (
            <View key={c.id} className="flex-row items-center gap-2 py-1">
              <View
                className="h-3 w-3 rounded-full"
                style={{ backgroundColor: c.color }}
              />
              <Text className="flex-1 text-base text-zinc-900 dark:text-zinc-50">
                {c.name}
              </Text>
              <Button
                label="Edit"
                accessibilityLabel={`Edit ${c.name}`}
                variant="secondary"
                onPress={() => setMode({ type: 'form', category: c })}
              />
              {c.isSystem ? null : (
                <Button
                  label="Archive"
                  accessibilityLabel={`Archive ${c.name}`}
                  variant="danger"
                  onPress={async () => {
                    setActionError(null);
                    try {
                      await archive.mutateAsync(c.id);
                    } catch (error) {
                      setActionError(errorMessage(error));
                    }
                  }}
                />
              )}
            </View>
          ))}
        </Card>
      ))}
    </ScrollView>
  );
}

function CategoryForm({
  category,
  onDone,
}: {
  category?: Category;
  onDone: () => void;
}) {
  const create = useCreateCategory();
  const update = useUpdateCategory();
  const [name, setName] = useState(category?.name ?? '');
  const [kind, setKind] = useState<Category['kind']>(
    category?.kind ?? 'expense',
  );
  const [color, setColor] = useState(category?.color ?? COLORS[0].value);
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function save() {
    const parsed = parseForm(categoryFormSchema, { name, kind, color });
    if (parsed.errors) return setErrors(parsed.errors);
    setErrors({});
    setFormError(null);
    try {
      if (category) {
        await update.mutateAsync({
          id: category.id,
          name: parsed.data.name,
          color: parsed.data.color,
        });
      } else {
        await create.mutateAsync({
          name: parsed.data.name,
          kind: parsed.data.kind,
          color: parsed.data.color,
        });
      }
      savedHaptic();
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  }

  return (
    <FormShell
      title={category ? 'Edit category' : 'New category'}
      onCancel={onDone}
    >
      <Field
        label="Name"
        value={name}
        onChangeText={setName}
        error={errors.name}
      />
      {category ? null : (
        <Choice
          label="Kind"
          options={[
            { value: 'expense', label: 'Expense' },
            { value: 'income', label: 'Income' },
          ]}
          value={kind}
          onChange={setKind}
        />
      )}
      <Choice
        label="Colour"
        options={[...COLORS]}
        value={color as (typeof COLORS)[number]['value']}
        onChange={setColor}
      />
      <FormError message={formError} />
      <Button
        label="Save"
        accessibilityLabel="Save category"
        disabled={create.isPending || update.isPending}
        onPress={() => void save()}
      />
    </FormShell>
  );
}
