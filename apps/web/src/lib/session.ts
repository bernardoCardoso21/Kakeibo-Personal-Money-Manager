import { createSession } from '@kakeibo/shared';

export const session = createSession({
  baseUrl: (import.meta.env.VITE_API_URL as string | undefined) ?? '',
});
