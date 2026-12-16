import type { Schemas } from '@kakeibo/api-client';
import { formatMoney } from '@kakeibo/shared';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { API, server } from '@/test/server';
import { bank1, eur, food, renderWithRouter, salary } from '@/test/utils';
import { QuickAddProvider } from '@/features/transactions/QuickAdd';
import { DashboardPage } from './DashboardPage';

const money = (cents: number) => formatMoney(cents).replace(/\s/g, ' ');

const dashboard = (
  over: Partial<Schemas['Dashboard']> = {},
): Schemas['Dashboard'] => ({
  today: '2026-12-15',
  incomeBar: {
    month: '2026-12',
    received: eur(150000),
    expected: eur(50000),
    capacity: eur(200000),
    spent: eur(40000),
    remaining: eur(160000),
    percent: 20,
    status: 'ok',
  },
  safeToSpendToday: eur(2734),
  netWorth: eur(1234567),
  allocatedToGoals: eur(300000),
  freeMoney: eur(934567),
  monthBudget: {
    effective: eur(100000),
    spent: eur(85000),
    remaining: eur(15000),
    percent: 85,
    status: 'warning',
  },
  upcomingRecurring: [
    {
      ruleId: 'r1',
      date: '2026-12-18',
      type: 'expense',
      amount: eur(1399),
      sourceId: bank1.id,
      categoryId: food.id,
      note: 'Netflix',
    },
    {
      ruleId: 'r2',
      date: '2026-12-20',
      type: 'income',
      amount: eur(150000),
      sourceId: bank1.id,
      categoryId: salary.id,
    },
  ],
  ...over,
});

const tx = (
  id: string,
  over: Partial<Schemas['Transaction']> = {},
): Schemas['Transaction'] => ({
  id,
  type: 'expense',
  amount: eur(1250),
  date: '2026-12-15',
  sourceId: bank1.id,
  categoryId: food.id,
  addsToBudget: false,
  createdAt: '2026-12-15T10:00:00Z',
  updatedAt: '2026-12-15T10:00:00Z',
  ...over,
});

function serve(d: Schemas['Dashboard'] = dashboard()) {
  let limit: string | null = null;
  server.use(
    http.get(`${API}/dashboard`, () => HttpResponse.json(d)),
    http.get(`${API}/sources`, () => HttpResponse.json({ items: [bank1] })),
    http.get(`${API}/categories`, () =>
      HttpResponse.json({ items: [food, salary] }),
    ),
    http.get(`${API}/transactions`, ({ request }) => {
      limit = new URL(request.url).searchParams.get('limit');
      return HttpResponse.json({
        items: [
          tx('t1', { note: 'Groceries' }),
          tx('t2', {
            type: 'income',
            categoryId: salary.id,
            amount: eur(150000),
            incomeKind: 'regular',
          }),
        ],
      });
    }),
  );
  return { limit: () => limit };
}

describe('DashboardPage', () => {
  it('shows the tiles with the API values', async () => {
    serve();
    renderWithRouter(<DashboardPage />);
    expect(await screen.findByTestId('safe-to-spend')).toHaveTextContent(
      money(2734),
    );
    expect(screen.getByTestId('net-worth')).toHaveTextContent(money(1234567));
    expect(screen.getByTestId('allocated')).toHaveTextContent(money(300000));
    expect(screen.getByTestId('free-money')).toHaveTextContent(money(934567));
    expect(screen.getByTestId('income-spent')).toHaveTextContent(money(40000));
  });

  it('shows month budget progress with its status', async () => {
    serve();
    renderWithRouter(<DashboardPage />);
    const budget = await screen.findByTestId('month-budget');
    expect(budget).toHaveTextContent(money(85000));
    expect(budget).toHaveTextContent(money(100000));
    expect(budget).toHaveTextContent(`${money(15000)} left`);
    expect(within(budget).getByText(/near the limit/i)).toBeInTheDocument();
    expect(within(budget).getByRole('progressbar')).toHaveAttribute(
      'aria-valuenow',
      '85',
    );
  });

  it('asks for a budget when none is set', async () => {
    serve(
      dashboard({
        monthBudget: {
          effective: eur(0),
          spent: eur(0),
          remaining: eur(0),
          percent: 0,
          status: 'ok',
        },
      }),
    );
    renderWithRouter(<DashboardPage />);
    const budget = await screen.findByTestId('month-budget');
    expect(within(budget).getByText(/no budget set/i)).toBeInTheDocument();
  });

  it('flags over-allocated goals', async () => {
    serve(
      dashboard({ allocatedToGoals: eur(1300000), freeMoney: eur(-65433) }),
    );
    renderWithRouter(<DashboardPage />);
    expect(await screen.findByTestId('free-money')).toHaveTextContent(
      money(-65433),
    );
    expect(screen.getByText(/over-allocated/i)).toBeInTheDocument();
  });

  it('lists upcoming recurring with names, dates and signed amounts', async () => {
    serve();
    renderWithRouter(<DashboardPage />);
    const upcoming = await screen.findByRole('list', { name: /upcoming/i });
    const items = await within(upcoming).findAllByRole('listitem');
    expect(items).toHaveLength(2);
    expect(items[0]).toHaveTextContent('Netflix');
    expect(items[0]).toHaveTextContent('18 Dec');
    expect(items[0]).toHaveTextContent(money(-1399));
    expect(await within(upcoming).findByText('Salary')).toBeInTheDocument();
    expect(items[1]).toHaveTextContent(`+${money(150000)}`);
  });

  it('says when nothing is due in the next 7 days', async () => {
    serve(dashboard({ upcomingRecurring: [] }));
    renderWithRouter(<DashboardPage />);
    expect(
      await screen.findByText(/nothing due in the next 7 days/i),
    ).toBeInTheDocument();
  });

  it('lists the 5 most recent transactions', async () => {
    const s = serve();
    renderWithRouter(<DashboardPage />);
    const recent = await screen.findByRole('list', { name: /recent/i });
    expect(await within(recent).findByText('Groceries')).toBeInTheDocument();
    expect(within(recent).getAllByRole('listitem')).toHaveLength(2);
    expect(recent).toHaveTextContent(money(-1250));
    expect(s.limit()).toBe('5');
  });
});

describe('DashboardPage quick add', () => {
  it('opens the new transaction drawer from the header button', async () => {
    serve();
    renderWithRouter(
      <QuickAddProvider>
        <DashboardPage />
      </QuickAddProvider>,
    );
    const add = await screen.findByRole('button', { name: /add transaction/i });
    expect(add).toHaveAttribute('aria-keyshortcuts', 'N');
    await userEvent.click(add);
    expect(
      screen.getByRole('dialog', { name: 'New transaction' }),
    ).toBeInTheDocument();
  });
});
