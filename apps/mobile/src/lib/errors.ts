import { ApiError } from '@kakeibo/shared';

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.detail ?? error.title;
  return 'Something went wrong. Check your connection and try again.';
}
