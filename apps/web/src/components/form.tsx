import { ApiError } from '@kakeibo/shared';
import type { ReactNode } from 'react';

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) return error.detail ?? error.title;
  return 'Something went wrong. Please try again.';
}

export function FormError({ message }: { message: string | null }) {
  if (!message) return null;
  return (
    <p
      role="alert"
      className="rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive"
    >
      {message}
    </p>
  );
}

export function FormActions({ children }: { children: ReactNode }) {
  return <div className="flex justify-end gap-2 pt-2">{children}</div>;
}
