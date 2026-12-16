import { Stack } from 'expo-router';
import { BudgetsScreen } from '@/features/budgets/BudgetsScreen';

export default function BudgetRoute() {
  return (
    <>
      <Stack.Screen options={{ headerShown: true, title: 'Budget' }} />
      <BudgetsScreen />
    </>
  );
}
