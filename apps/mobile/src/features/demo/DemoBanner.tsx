import { useConfig } from '@kakeibo/shared';
import { Text, View } from 'react-native';

export function DemoBanner() {
  const { data } = useConfig();
  if (!data?.demoMode) return null;
  return (
    <View
      accessibilityRole="summary"
      className="rounded-lg bg-amber-100 px-3 py-2 dark:bg-amber-900"
    >
      <Text className="text-center text-sm font-medium text-amber-900 dark:text-amber-50">
        Demo — data resets daily at 00:05 Lisbon time
      </Text>
    </View>
  );
}
