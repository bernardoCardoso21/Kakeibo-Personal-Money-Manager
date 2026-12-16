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
import { SessionUnavailableError, type Session, type User } from './session';

export type AuthStatus =
  'loading' | 'authenticated' | 'unauthenticated' | 'offline';

export interface AuthState {
  status: AuthStatus;
  user: User | null;
  login(email: string, password: string): Promise<void>;
  demoLogin(): Promise<void>;
  logout(): Promise<void>;
  retry(): Promise<void>;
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

  const restore = useCallback(
    async (isActive: () => boolean = () => true) => {
      try {
        const restored = await session.bootstrap();
        if (!isActive()) return;
        setUser(restored);
        setStatus(restored ? 'authenticated' : 'unauthenticated');
      } catch (error) {
        if (!isActive()) return;
        setUser(null);
        setStatus(
          error instanceof SessionUnavailableError
            ? 'offline'
            : 'unauthenticated',
        );
      }
    },
    [session],
  );

  useEffect(() => {
    let active = true;
    void restore(() => active);
    const off = session.onExpired(() => {
      queryClient.clear();
      setUser(null);
      setStatus('unauthenticated');
    });
    return () => {
      active = false;
      off();
    };
  }, [session, queryClient, restore]);

  const retry = useCallback(() => restore(), [restore]);

  const login = useCallback(
    async (email: string, password: string) => {
      const signedIn = await session.login(email, password);
      setUser(signedIn);
      setStatus('authenticated');
    },
    [session],
  );

  const demoLogin = useCallback(async () => {
    const signedIn = await session.demoLogin();
    setUser(signedIn);
    setStatus('authenticated');
  }, [session]);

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
    () => ({ status, user, login, demoLogin, logout, retry }),
    [status, user, login, demoLogin, logout, retry],
  );
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthState {
  const value = useContext(AuthContext);
  if (!value) throw new Error('useAuth must be used inside <AuthProvider>');
  return value;
}
