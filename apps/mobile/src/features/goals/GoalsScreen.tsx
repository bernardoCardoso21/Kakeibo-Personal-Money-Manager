import type { Schemas } from '@kakeibo/api-client';
import {
  contributionFormSchema,
  formatMoney,
  goalFormSchema,
  money,
  useCreateContribution,
  useCreateGoal,
  useDeleteGoal,
  centsToInput,
  useGoals,
  useUpdateGoal,
} from '@kakeibo/shared';
import { useState } from 'react';
import { RefreshControl, ScrollView, Text, View } from 'react-native';
import { Button, Choice, Field, FormError, FormShell } from '@/components/form';
import { Card, ErrorState, Loading } from '@/components/ui';
import { errorMessage } from '@/lib/errors';
import { savedHaptic } from '@/lib/haptics';
import { parseForm, type FieldErrors } from '@/lib/forms';

type Goal = Schemas['Goal'];
type Mode =
  | { type: 'list' }
  | { type: 'create' }
  | { type: 'edit'; goal: Goal }
  | { type: 'contribute'; goal: Goal };

export function GoalsScreen({ today }: { today: string }) {
  const goals = useGoals();
  const remove = useDeleteGoal();
  const update = useUpdateGoal();
  const [mode, setMode] = useState<Mode>({ type: 'list' });
  const [actionError, setActionError] = useState<string | null>(null);

  if (goals.isPending) return <Loading />;
  if (goals.error)
    return (
      <ErrorState
        message={errorMessage(goals.error)}
        onRetry={() => void goals.refetch()}
      />
    );
  const back = () => setMode({ type: 'list' });
  if (mode.type === 'create') return <GoalForm onDone={back} />;
  if (mode.type === 'edit') return <GoalForm goal={mode.goal} onDone={back} />;
  if (mode.type === 'contribute')
    return <ContributionForm goal={mode.goal} today={today} onDone={back} />;

  return (
    <ScrollView
      contentContainerClassName="gap-3 p-4"
      refreshControl={
        <RefreshControl
          refreshing={goals.isRefetching}
          onRefresh={() => void goals.refetch()}
        />
      }
    >
      <Button label="Add goal" onPress={() => setMode({ type: 'create' })} />
      <FormError message={actionError} />
      {goals.data.length === 0 ? (
        <Text className="text-center text-base text-zinc-500">
          No goals yet
        </Text>
      ) : null}
      {goals.data.map((g) => (
        <Card key={g.id}>
          <View className="flex-row items-center justify-between">
            <Text className="text-base font-semibold text-zinc-900 dark:text-zinc-50">
              {g.name}
            </Text>
            <Text className="text-sm text-zinc-500">{`${Math.round(g.percent)}%`}</Text>
          </View>
          <View
            accessible
            role="progressbar"
            accessibilityLabel={`${g.name} progress`}
            accessibilityValue={{
              min: 0,
              max: 100,
              now: Math.min(Math.round(g.percent), 100),
            }}
            className="my-1 h-3 overflow-hidden rounded-full bg-zinc-200 dark:bg-zinc-800"
          >
            <View
              style={{
                width: `${Math.min(g.percent, 100)}%`,
                backgroundColor: g.color,
                height: '100%',
              }}
            />
          </View>
          <Text className="text-sm text-zinc-600 dark:text-zinc-400">
            {`${formatMoney(g.saved)} of ${formatMoney(g.target)}`}
          </Text>
          {g.requiredPerMonth ? (
            <Text className="text-sm text-zinc-500">
              {`${formatMoney(g.requiredPerMonth)} per month to reach it`}
            </Text>
          ) : null}
          <View className="flex-row gap-2 pt-2">
            <View className="flex-1">
              <Button
                label="Contribute"
                accessibilityLabel={`Contribute to ${g.name}`}
                onPress={() => setMode({ type: 'contribute', goal: g })}
              />
            </View>
            <View className="flex-1">
              <Button
                label="Edit"
                accessibilityLabel={`Edit ${g.name}`}
                variant="secondary"
                onPress={() => setMode({ type: 'edit', goal: g })}
              />
            </View>
            <View className="flex-1">
              <Button
                label="Archive"
                accessibilityLabel={`Archive ${g.name}`}
                variant="secondary"
                onPress={async () => {
                  setActionError(null);
                  try {
                    await update.mutateAsync({ id: g.id, archived: true });
                  } catch (error) {
                    setActionError(errorMessage(error));
                  }
                }}
              />
            </View>
            <View className="flex-1">
              <Button
                label="Delete"
                accessibilityLabel={`Delete ${g.name}`}
                variant="danger"
                onPress={async () => {
                  setActionError(null);
                  try {
                    await remove.mutateAsync(g.id);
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

function GoalForm({ goal, onDone }: { goal?: Goal; onDone: () => void }) {
  const create = useCreateGoal();
  const update = useUpdateGoal();
  const [name, setName] = useState(goal?.name ?? '');
  const [target, setTarget] = useState(
    goal ? centsToInput(goal.target.amountCents) : '',
  );
  const [deadline, setDeadline] = useState(goal?.deadline ?? '');
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function save() {
    const parsed = parseForm(goalFormSchema, { name, target, deadline });
    if (parsed.errors) return setErrors(parsed.errors);
    setErrors({});
    setFormError(null);
    try {
      if (goal)
        await update.mutateAsync({
          id: goal.id,
          name: parsed.data.name,
          target: money(parsed.data.targetCents),
          deadline: parsed.data.deadline ?? null,
        });
      else
        await create.mutateAsync({
          name: parsed.data.name,
          target: money(parsed.data.targetCents),
          deadline: parsed.data.deadline,
        });
      savedHaptic();
      onDone();
    } catch (error) {
      setFormError(errorMessage(error));
    }
  }

  return (
    <FormShell title={goal ? 'Edit goal' : 'New goal'} onCancel={onDone}>
      <Field
        label="Name"
        value={name}
        onChangeText={setName}
        error={errors.name}
      />
      <Field
        label="Target"
        value={target}
        onChangeText={setTarget}
        keyboardType="decimal-pad"
        error={errors.target}
      />
      <Field
        label="Deadline (YYYY-MM-DD, optional)"
        value={deadline}
        onChangeText={setDeadline}
        keyboardType="numbers-and-punctuation"
        error={errors.deadline}
      />
      <FormError message={formError} />
      <Button
        label="Save"
        accessibilityLabel="Save goal"
        disabled={create.isPending || update.isPending}
        onPress={() => void save()}
      />
    </FormShell>
  );
}

function ContributionForm({
  goal,
  today,
  onDone,
}: {
  goal: Goal;
  today: string;
  onDone: () => void;
}) {
  const create = useCreateContribution();
  const [direction, setDirection] = useState<'contribute' | 'withdraw'>(
    'contribute',
  );
  const [amount, setAmount] = useState('');
  const [note, setNote] = useState('');
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function save() {
    const parsed = parseForm(contributionFormSchema, {
      direction,
      amount,
      date: today,
      note,
    });
    if (parsed.errors) return setErrors(parsed.errors);
    setErrors({});
    setFormError(null);
    try {
      await create.mutateAsync({
        goalId: goal.id,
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
    <FormShell title={goal.name} onCancel={onDone}>
      <Choice
        label="Action"
        options={[
          { value: 'contribute', label: 'Contribute' },
          { value: 'withdraw', label: 'Withdraw' },
        ]}
        value={direction}
        onChange={setDirection}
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
        accessibilityLabel="Save contribution"
        disabled={create.isPending}
        onPress={() => void save()}
      />
    </FormShell>
  );
}
