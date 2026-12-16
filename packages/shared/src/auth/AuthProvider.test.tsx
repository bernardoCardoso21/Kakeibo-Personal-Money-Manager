import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { describe, expect, it, vi } from 'vitest';
import { AuthProvider, useAuth } from './AuthProvider';
import { SessionUnavailableError, type Session } from './session';

const user = { id: 'u1', email: 'a@b.pt', createdAt: '2026-12-01T00:00:00Z' };

function fakeSession(bootstrap: Session['bootstrap']): Session {
  return {
    client: {} as Session['client'],
    getAccessToken: () => undefined,
    login: vi.fn(),
    demoLogin: vi.fn(),
    logout: vi.fn(),
    bootstrap,
    onExpired: () => () => {},
  };
}

describe('AuthProvider', () => {
  it('is offline when the API cannot be reached, and retries into the session', async () => {
    const bootstrap = vi
      .fn<Session['bootstrap']>()
      .mockRejectedValueOnce(new SessionUnavailableError())
      .mockResolvedValueOnce(user);
    const session = fakeSession(bootstrap);
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={new QueryClient()}>
        <AuthProvider session={session}>{children}</AuthProvider>
      </QueryClientProvider>
    );
    const { result } = renderHook(() => useAuth(), { wrapper });
    await waitFor(() => expect(result.current.status).toBe('offline'));
    await act(() => result.current.retry());
    expect(result.current.status).toBe('authenticated');
    expect(result.current.user).toEqual(user);
  });

  it('signs in through the demo login', async () => {
    const session = fakeSession(vi.fn().mockResolvedValue(null));
    vi.mocked(session.demoLogin).mockResolvedValue(user);
    const wrapper = ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={new QueryClient()}>
        <AuthProvider session={session}>{children}</AuthProvider>
      </QueryClientProvider>
    );
    const { result } = renderHook(() => useAuth(), { wrapper });
    await waitFor(() => expect(result.current.status).toBe('unauthenticated'));
    await act(() => result.current.demoLogin());
    expect(result.current.status).toBe('authenticated');
    expect(result.current.user).toEqual(user);
  });
});
