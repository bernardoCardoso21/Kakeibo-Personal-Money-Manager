import { useQueryClient } from '@tanstack/react-query';
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react';
import type { Session, User } from './session';

export type AuthStatus = 'loading' | 'authenticated' | 'unauthenticated';

export interface AuthState {
  status: AuthStatus;
  user: User | null;
  login(email: string, password: string): Promise<void>;
  logout(): Promise<void>;
}

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({
  session,
  children,
}: {
  session: Session;
  children: ReactNode;
}) {
  const queryClient = useQueryClient();
  const [status, setStatus] = useState<AuthStatus>('loading');
  const [user, setUser] = useState<User | null>(null);

  useEffect(() => {
    let active = true;
    session.bootstrap().then((restored) => {
      if (!active) return;
      setUser(restored);
      setStatus(restored ? 'authenticated' : 'unauthenticated');
    });
    const off = session.onExpired(() => {
      queryClient.clear();
      setUser(null);
      setStatus('unauthenticated');
    });
    return () => {
      active = false;
      off();
    };
  }, [session, queryClient]);

  const login = useCallback(
    async (email: string, password: string) => {
      const signedIn = await session.login(email, password);
      setUser(signedIn);
      setStatus('authenticated');
    },
    [session],
  );

  const logout = useCallback(async () => {
    try {
      await session.logout();
    } finally {
      queryClient.clear();
      setUser(null);
      setStatus('unauthenticated');
    }
  }, [session, queryClient]);

  const value = useMemo(
    () => ({ status, user, login, logout }),
    [status, user, login, logout],
  );
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthState {
  const value = useContext(AuthContext);
  if (!value) throw new Error('useAuth must be used inside <AuthProvider>');
  return value;
}
