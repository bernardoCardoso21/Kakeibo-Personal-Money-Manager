import type { ZodType } from 'zod';

export type FieldErrors = Record<string, string>;

export function parseForm<O>(
  schema: ZodType<O, unknown>,
  input: unknown,
): { data: O; errors?: undefined } | { data?: undefined; errors: FieldErrors } {
  const result = schema.safeParse(input);
  if (result.success) return { data: result.data };
  const errors: FieldErrors = {};
  for (const issue of result.error.issues) {
    const key = String(issue.path[0] ?? '_');
    errors[key] ??= issue.message;
  }
  return { errors };
}
