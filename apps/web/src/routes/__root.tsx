import { createRootRouteWithContext, Outlet } from '@tanstack/react-router';
import type { AuthState } from '@kakeibo/shared';

export const Route = createRootRouteWithContext<{ auth: AuthState }>()({
  component: () => <Outlet />,
});
