import { Stack } from 'expo-router';
import { CategoriesScreen } from '@/features/categories/CategoriesScreen';

export default function CategoriesRoute() {
  return (
    <>
      <Stack.Screen options={{ headerShown: true, title: 'Categories' }} />
      <CategoriesScreen />
    </>
  );
}
