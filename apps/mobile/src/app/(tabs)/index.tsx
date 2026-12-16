import { useAuth } from '@kakeibo/shared';
import { Text, View } from 'react-native';

export default function Home() {
  const { user } = useAuth();
  return (
    <View className="flex-1 items-center justify-center">
      <Text>Signed in as {user?.email}</Text>
    </View>
  );
}
