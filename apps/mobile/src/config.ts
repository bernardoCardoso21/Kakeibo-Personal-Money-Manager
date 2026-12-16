import { Platform } from 'react-native';

export function resolveApiBaseUrl(
  fromEnv: string | undefined,
  os: string,
): string {
  if (fromEnv) return fromEnv.replace(/\/+$/, '');
  return os === 'android' ? 'http://10.0.2.2:8080' : 'http://localhost:8080';
}

export const apiBaseUrl = resolveApiBaseUrl(
  process.env.EXPO_PUBLIC_API_URL,
  Platform.OS,
);
