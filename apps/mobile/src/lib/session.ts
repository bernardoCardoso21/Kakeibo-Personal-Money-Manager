import { createSession } from '@kakeibo/shared';
import { apiBaseUrl } from '@/config';
import { secureTokenStore } from '@/features/auth/secureTokenStore';

export const session = createSession({
  baseUrl: apiBaseUrl,
  client: 'mobile',
  tokenStore: secureTokenStore,
});
