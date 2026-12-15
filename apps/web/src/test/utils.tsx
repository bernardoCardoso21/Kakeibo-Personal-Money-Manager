import { createApiClient, type Schemas } from '@kakeibo/api-client';
import { ApiProvider } from '@kakeibo/shared';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  RouterProvider,
} from '@tanstack/react-router';
import { render } from '@testing-library/react';
import type { ReactElement } from 'react';
import { API } from './server';

export function renderWithApi(ui: ReactElement) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const client = createApiClient({ baseUrl: API });
  return render(
    <QueryClientProvider client={queryClient}>
      <ApiProvider client={client}>{ui}</ApiProvider>
    </QueryClientProvider>,
  );
}

// Renders ui on every path of an in-memory router, for components that use Link or search params.
export function renderWithRouter(ui: ReactElement, url = '/') {
  const rootRoute = createRootRoute({ component: Outlet });
  const pageRoute = createRoute({
    getParentRoute: () => rootRoute,
    path: '$',
    component: () => ui,
  });
  const router = createRouter({
    routeTree: rootRoute.addChildren([pageRoute]),
    history: createMemoryHistory({ initialEntries: [url] }),
  });
  return {
    ...renderWithApi(<RouterProvider router={router} />),
    router,
  };
}

export const eur = (amountCents: number) => ({
  amountCents,
  currency: 'EUR' as const,
});

export const bank1: Schemas['Source'] = {
  id: '11111111-1111-4111-8111-111111111111',
  name: 'Bank 1',
  kind: 'bank',
  openingBalance: eur(100000),
  balance: eur(100000),
  color: '#0f766e',
  icon: 'landmark',
  createdAt: '2026-12-01T00:00:00Z',
  updatedAt: '2026-12-01T00:00:00Z',
};

export const bank2: Schemas['Source'] = {
  ...bank1,
  id: '22222222-2222-4222-8222-222222222222',
  name: 'Bank 2',
  openingBalance: eur(0),
  balance: eur(0),
};

export const food: Schemas['Category'] = {
  id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
  name: 'Food',
  kind: 'expense',
  color: '#f97316',
  icon: 'utensils',
  isSystem: true,
  sortOrder: 1,
};

export const salary: Schemas['Category'] = {
  id: 'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb',
  name: 'Salary',
  kind: 'income',
  color: '#16a34a',
  icon: 'banknote',
  isSystem: true,
  sortOrder: 1,
};
