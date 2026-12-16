import { todayLocal } from '@kakeibo/shared';
import { router } from 'expo-router';
import { useState } from 'react';
import { TransactionsList } from '@/features/transactions/TransactionsList';

export default function TransactionsTab() {
  const [today] = useState(() => todayLocal());
  return (
    <TransactionsList
      today={today}
      onEdit={(id) =>
        router.push({ pathname: '/transaction/[id]', params: { id } })
      }
    />
  );
}
