import type { TokenStore } from '@kakeibo/shared';
import * as SecureStore from 'expo-secure-store';

const KEY = 'kakeibo.refreshToken';

export const secureTokenStore: TokenStore = {
  get: () => SecureStore.getItemAsync(KEY),
  set: (token) => SecureStore.setItemAsync(KEY, token),
  clear: () => SecureStore.deleteItemAsync(KEY),
};
