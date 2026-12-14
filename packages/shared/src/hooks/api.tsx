import type { ApiClient, Schemas } from '@kakeibo/api-client';
import { createContext, useContext, type ReactNode } from 'react';

export class ApiError extends Error {
  readonly status: number;
  readonly title: string;
  readonly detail?: string;
  readonly problem?: Schemas['Problem'];

  constructor(status: number, problem?: Partial<Schemas['Problem']>) {
    super(
      problem?.detail ??
        problem?.title ??
        `Request failed with status ${status}`,
    );
    this.name = 'ApiError';
    this.status = status;
    this.title = problem?.title ?? 'Request failed';
    this.detail = problem?.detail;
    this.problem = problem as Schemas['Problem'] | undefined;
  }
}

export async function unwrap<T>(
  request: Promise<{ data?: T; error?: unknown; response: Response }>,
): Promise<T> {
  const { data, error, response } = await request;
  if (error !== undefined || !response.ok) {
    throw new ApiError(
      response.status,
      (error ?? undefined) as Partial<Schemas['Problem']> | undefined,
    );
  }
  return data as T;
}

const ApiContext = createContext<ApiClient | null>(null);

export function ApiProvider({
  client,
  children,
}: {
  client: ApiClient;
  children: ReactNode;
}) {
  return <ApiContext.Provider value={client}>{children}</ApiContext.Provider>;
}

export function useApi(): ApiClient {
  const client = useContext(ApiContext);
  if (!client) throw new Error('useApi must be used inside <ApiProvider>');
  return client;
}
