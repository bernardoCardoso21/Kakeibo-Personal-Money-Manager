import type { Schemas } from '@kakeibo/api-client';
import { useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { QuickAddForm } from '@/features/quick-add/QuickAddForm';
import { IncomeForm } from './IncomeForm';
import { TransferEditForm } from './TransferEditForm';

export function TransactionEditor({
  today,
  transaction,
  onSaved,
}: {
  today: string;
  transaction: Schemas['Transaction'];
  onSaved: () => void;
}) {
  switch (transaction.type) {
    case 'expense':
      return (
        <QuickAddForm
          today={today}
          transaction={transaction}
          onSaved={onSaved}
        />
      );
    case 'income':
      return (
        <IncomeForm today={today} transaction={transaction} onSaved={onSaved} />
      );
    case 'transfer':
      return (
        <TransferEditForm
          today={today}
          transaction={transaction}
          onSaved={onSaved}
        />
      );
    case 'adjustment':
      return (
        <View className="p-4">
          <Text className="text-base text-zinc-700 dark:text-zinc-300">
            Adjustments are created by reconciling a source.
          </Text>
        </View>
      );
  }
}

const KINDS = [
  ['expense', 'Expense'],
  ['income', 'Income'],
] as const;

export function NewTransaction({
  today,
  onSaved,
}: {
  today: string;
  onSaved: () => void;
}) {
  const [kind, setKind] = useState<'expense' | 'income'>('expense');
  return (
    <View className="flex-1">
      <View className="flex-row gap-2 p-4 pb-0">
        {KINDS.map(([k, label]) => (
          <Pressable
            key={k}
            role="tab"
            accessibilityLabel={label}
            accessibilityState={{ selected: kind === k }}
            onPress={() => setKind(k)}
            className={`flex-1 items-center rounded-lg py-2 ${kind === k ? 'bg-emerald-600' : 'bg-zinc-200 dark:bg-zinc-800'}`}
          >
            <Text
              className={
                kind === k
                  ? 'font-semibold text-white'
                  : 'text-zinc-900 dark:text-zinc-50'
              }
            >
              {label}
            </Text>
          </Pressable>
        ))}
      </View>
      {kind === 'expense' ? (
        <QuickAddForm today={today} onSaved={onSaved} />
      ) : (
        <IncomeForm today={today} onSaved={onSaved} />
      )}
    </View>
  );
}
