import { useAuth } from '@kakeibo/shared';
import { KeyboardAvoidingView, Platform, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import { LoginForm } from '@/features/auth/LoginForm';
import { TryDemoButton } from '@/features/demo/TryDemoButton';

export default function LoginScreen() {
  const { login, demoLogin } = useAuth();
  return (
    <SafeAreaView className="flex-1 bg-white dark:bg-zinc-950">
      <KeyboardAvoidingView
        behavior={Platform.OS === 'ios' ? 'padding' : undefined}
        className="flex-1 justify-center px-6"
      >
        <View className="mb-8 gap-1">
          <Text className="text-3xl font-bold text-zinc-900 dark:text-zinc-50">
            Kakeibo
          </Text>
          <Text className="text-base text-zinc-500">Sign in to continue</Text>
        </View>
        <LoginForm onSubmit={({ email, password }) => login(email, password)} />
        <TryDemoButton onDemo={demoLogin} />
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
