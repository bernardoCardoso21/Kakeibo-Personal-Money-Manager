import { Pressable, Text, View } from 'react-native';
import { Card } from '@/components/ui';

export function MoreView({
  email,
  apiUrl,
  onLogout,
}: {
  email: string;
  apiUrl: string;
  onLogout: () => void;
}) {
  return (
    <View className="gap-3 p-4">
      <Card>
        <Text className="text-sm text-zinc-500">Signed in as</Text>
        <Text className="text-base text-zinc-900 dark:text-zinc-50">
          {email}
        </Text>
      </Card>
      <Card>
        <Text className="text-sm text-zinc-500">API</Text>
        <Text className="text-base text-zinc-900 dark:text-zinc-50">
          {apiUrl}
        </Text>
      </Card>
      <Pressable
        role="button"
        accessibilityLabel="Log out"
        onPress={onLogout}
        className="items-center rounded-lg border border-red-300 py-3 active:opacity-80 dark:border-red-800"
      >
        <Text className="text-base font-semibold text-red-700 dark:text-red-400">
          Log out
        </Text>
      </Pressable>
    </View>
  );
}
