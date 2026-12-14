import { createRootRouteWithContext, Outlet } from '@tanstack/react-router';
import type { AuthState } from '@/features/auth/AuthProvider';

export const Route = createRootRouteWithContext<{ auth: AuthState }>()({
  component: () => <Outlet />,
});
