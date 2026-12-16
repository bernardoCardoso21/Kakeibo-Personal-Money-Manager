import Ionicons from '@expo/vector-icons/Ionicons';
import { router, Tabs } from 'expo-router';
import { Pressable, View, type ColorValue } from 'react-native';

type IconName = keyof typeof Ionicons.glyphMap;

const icon =
  (name: IconName) =>
  ({ color, size }: { color: ColorValue; size: number }) => (
    <Ionicons name={name} color={color as string} size={size} />
  );

export default function TabsLayout() {
  return (
    <Tabs screenOptions={{ tabBarActiveTintColor: '#059669' }}>
      <Tabs.Screen
        name="index"
        options={{ title: 'Home', tabBarIcon: icon('home-outline') }}
      />
      <Tabs.Screen
        name="transactions"
        options={{ title: 'Transactions', tabBarIcon: icon('list-outline') }}
      />
      <Tabs.Screen
        name="add"
        options={{
          title: 'Add',
          tabBarLabel: () => null,
          tabBarButton: () => (
            <View className="flex-1 items-center">
              <Pressable
                role="button"
                accessibilityLabel="Add expense"
                onPress={() => router.push('/add')}
                className="-mt-5 h-14 w-14 items-center justify-center rounded-full bg-emerald-600 shadow-lg active:opacity-80"
              >
                <Ionicons name="add" size={32} color="white" />
              </Pressable>
            </View>
          ),
        }}
      />
      <Tabs.Screen
        name="reports"
        options={{ title: 'Reports', tabBarIcon: icon('pie-chart-outline') }}
      />
      <Tabs.Screen
        name="more"
        options={{ title: 'More', tabBarIcon: icon('ellipsis-horizontal') }}
      />
    </Tabs>
  );
}
