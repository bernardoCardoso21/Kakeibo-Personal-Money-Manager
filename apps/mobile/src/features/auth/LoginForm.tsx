import {
  loginFormSchema,
  type LoginForm as LoginValues,
} from '@kakeibo/shared';
import { useState } from 'react';
import {
  ActivityIndicator,
  Pressable,
  Text,
  TextInput,
  View,
} from 'react-native';
import { errorMessage } from '@/lib/errors';

type FieldErrors = Partial<Record<keyof LoginValues, string>>;

export function LoginForm({
  onSubmit,
}: {
  onSubmit: (values: LoginValues) => Promise<void>;
}) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [errors, setErrors] = useState<FieldErrors>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  async function submit() {
    const parsed = loginFormSchema.safeParse({ email: email.trim(), password });
    if (!parsed.success) {
      const next: FieldErrors = {};
      for (const issue of parsed.error.issues) {
        const key = issue.path[0] as keyof LoginValues;
        next[key] ??= issue.message;
      }
      setErrors(next);
      return;
    }
    setErrors({});
    setFormError(null);
    setSubmitting(true);
    try {
      await onSubmit(parsed.data);
    } catch (error) {
      setFormError(errorMessage(error));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <View className="gap-4">
      <Field label="Email" error={errors.email}>
        <TextInput
          accessibilityLabel="Email"
          className="rounded-lg border border-zinc-300 px-3 py-3 text-base text-zinc-900 dark:border-zinc-700 dark:text-zinc-100"
          autoCapitalize="none"
          autoComplete="email"
          keyboardType="email-address"
          textContentType="username"
          value={email}
          onChangeText={setEmail}
        />
      </Field>
      <Field label="Password" error={errors.password}>
        <TextInput
          accessibilityLabel="Password"
          className="rounded-lg border border-zinc-300 px-3 py-3 text-base text-zinc-900 dark:border-zinc-700 dark:text-zinc-100"
          secureTextEntry
          autoComplete="current-password"
          textContentType="password"
          value={password}
          onChangeText={setPassword}
          onSubmitEditing={submit}
        />
      </Field>
      {formError ? (
        <Text
          role="alert"
          className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700 dark:bg-red-950 dark:text-red-300"
        >
          {formError}
        </Text>
      ) : null}
      <Pressable
        role="button"
        accessibilityLabel="Sign in"
        accessibilityState={{ disabled: submitting }}
        disabled={submitting}
        onPress={submit}
        className="items-center rounded-lg bg-emerald-600 py-3 active:opacity-80 disabled:opacity-50"
      >
        {submitting ? (
          <ActivityIndicator color="white" />
        ) : (
          <Text className="text-base font-semibold text-white">Sign in</Text>
        )}
      </Pressable>
    </View>
  );
}

function Field({
  label,
  error,
  children,
}: {
  label: string;
  error?: string;
  children: React.ReactNode;
}) {
  return (
    <View className="gap-1">
      <Text className="text-sm font-medium text-zinc-700 dark:text-zinc-300">
        {label}
      </Text>
      {children}
      {error ? <Text className="text-sm text-red-600">{error}</Text> : null}
    </View>
  );
}
