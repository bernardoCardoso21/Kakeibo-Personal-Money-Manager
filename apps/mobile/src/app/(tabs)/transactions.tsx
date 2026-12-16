import { router } from 'expo-router';
import { TransactionsList } from '@/features/transactions/TransactionsList';
import { useToday } from '@/lib/useToday';

export default function TransactionsTab() {
  const today = useToday();
  return (
    <TransactionsList
      today={today}
      onEdit={(id) =>
        router.push({ pathname: '/transaction/[id]', params: { id } })
      }
    />
  );
}
