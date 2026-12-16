import type { ReactNode } from 'react';
import { Pressable, ScrollView, Text, TextInput, View } from 'react-native';

export function Field({
  label,
  value,
  onChangeText,
  error,
  keyboardType,
  placeholder,
  multiline,
}: {
  label: string;
  value: string;
  onChangeText: (text: string) => void;
  error?: string;
  keyboardType?: 'default' | 'decimal-pad' | 'numbers-and-punctuation';
  placeholder?: string;
  multiline?: boolean;
}) {
  return (
    <View className="gap-1">
      <Text className="text-sm text-zinc-500">{label}</Text>
      <TextInput
        accessibilityLabel={label}
        value={value}
        onChangeText={onChangeText}
        keyboardType={keyboardType}
        placeholder={placeholder}
        multiline={multiline}
        autoCapitalize="none"
        className="rounded-lg border border-zinc-300 bg-white px-3 py-2 text-base text-zinc-900 dark:border-zinc-700 dark:bg-zinc-900 dark:text-zinc-50"
      />
      {error ? <Text className="text-sm text-red-600">{error}</Text> : null}
    </View>
  );
}

export function Choice<T extends string>({
  label,
  options,
  value,
  onChange,
  error,
  accessibilityPrefix,
  accessibilitySuffix,
}: {
  label: string;
  options: Array<{ value: T; label: string }>;
  value: T | '';
  onChange: (value: T) => void;
  error?: string;
  accessibilityPrefix?: string;
  accessibilitySuffix?: string;
}) {
  return (
    <View className="gap-1">
      <Text className="text-sm text-zinc-500">{label}</Text>
      <View className="flex-row flex-wrap gap-2">
        {options.map((o) => {
          const selected = o.value === value;
          return (
            <Pressable
              key={o.value}
              role="button"
              accessibilityLabel={`${accessibilityPrefix ?? ''}${o.label}${accessibilitySuffix ?? ''}`}
              accessibilityState={{ selected }}
              onPress={() => onChange(o.value)}
              className={`rounded-full px-3 py-2 ${selected ? 'bg-emerald-600' : 'bg-zinc-200 dark:bg-zinc-800'}`}
            >
              <Text
                className={
                  selected
                    ? 'font-semibold text-white'
                    : 'text-zinc-900 dark:text-zinc-50'
                }
              >
                {o.label}
              </Text>
            </Pressable>
          );
        })}
      </View>
      {error ? <Text className="text-sm text-red-600">{error}</Text> : null}
    </View>
  );
}

export function Button({
  label,
  accessibilityLabel,
  onPress,
  variant = 'primary',
  disabled,
}: {
  label: string;
  accessibilityLabel?: string;
  onPress: () => void;
  variant?: 'primary' | 'secondary' | 'danger';
  disabled?: boolean;
}) {
  const styles = {
    primary: ['bg-emerald-600', 'font-semibold text-white'],
    secondary: [
      'bg-zinc-200 dark:bg-zinc-800',
      'text-zinc-900 dark:text-zinc-50',
    ],
    danger: [
      'border border-red-300 dark:border-red-800',
      'text-red-700 dark:text-red-400',
    ],
  }[variant];
  return (
    <Pressable
      role="button"
      accessibilityLabel={accessibilityLabel ?? label}
      accessibilityState={{ disabled: !!disabled }}
      disabled={disabled}
      onPress={onPress}
      className={`items-center rounded-lg px-4 py-3 active:opacity-80 ${styles[0]} ${disabled ? 'opacity-50' : ''}`}
    >
      <Text className={`text-base ${styles[1]}`}>{label}</Text>
    </Pressable>
  );
}

export function FormError({ message }: { message: string | null }) {
  return message ? (
    <Text accessibilityRole="alert" className="text-sm text-red-600">
      {message}
    </Text>
  ) : null;
}

export function Section({
  title,
  children,
}: {
  title: string;
  children: ReactNode;
}) {
  return (
    <View className="gap-3">
      <Text className="text-lg font-semibold text-zinc-900 dark:text-zinc-50">
        {title}
      </Text>
      {children}
    </View>
  );
}

export function FormShell({
  title,
  children,
  onCancel,
}: {
  title: string;
  children: ReactNode;
  onCancel?: () => void;
}) {
  return (
    <ScrollView
      contentContainerClassName="gap-4 p-4"
      keyboardShouldPersistTaps="handled"
    >
      <Section title={title}>{children}</Section>
      {onCancel ? (
        <Button label="Cancel" variant="secondary" onPress={onCancel} />
      ) : null}
    </ScrollView>
  );
}
