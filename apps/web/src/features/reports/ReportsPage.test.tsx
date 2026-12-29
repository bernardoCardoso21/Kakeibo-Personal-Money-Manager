import type { Schemas } from '@kakeibo/api-client';
import { addDays, formatMoney } from '@kakeibo/shared';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { API, server } from '@/test/server';
import { eur, food, renderWithRouter } from '@/test/utils';
import { ReportsPage } from './ReportsPage';
import { stream, trend } from './trendFixtures';

const money = (cents: number) => formatMoney(cents).replace(/\s/g, ' ');

const trips = {
  ...food,
  id: 'cccccccc-cccc-4ccc-8ccc-cccccccccccc',
  name: 'Trips',
  color: '#0ea5e9',
};

function summary(
  kind: Schemas['PeriodKind'],
  key: string,
  start: string,
  days: number,
  over: Partial<Schemas['PeriodSummary']> = {},
): Schemas['PeriodSummary'] {
  return {
    period: { kind, key, start, end: addDays(start, days - 1) },
    income: eur(200000),
    expense: eur(60000),
    net: eur(140000),
    budget: eur(100000),
    spent: eur(60000),
    remaining: eur(40000),
    percent: 60,
    status: 'ok',
    byCategory: [
      {
        categoryId: trips.id,
        name: 'Trips',
        color: trips.color,
        icon: 'plane',
        amount: eur(45000),
        percent: 75,
      },
      {
        categoryId: food.id,
        name: 'Food',
        color: food.color,
        icon: 'utensils',
        amount: eur(15000),
        percent: 25,
      },
    ],
    byDay: Array.from({ length: kind === 'day' ? 1 : days }, (_, i) => ({
      date: addDays(start, i),
      income: eur(0),
      expense: eur(i === 0 ? 60000 : 0),
      budget: eur(3225),
    })),
    ...over,
  };
}

function serve() {
  const seen: string[] = [];
  server.use(
    http.get(`${API}/summary/month/:key`, ({ params }) => {
      const key = String(params.key);
      seen.push(`month ${key}`);
      return HttpResponse.json(summary('month', key, `${key}-01`, 31));
    }),
    http.get(`${API}/summary/week/:key`, ({ params }) => {
      const key = String(params.key);
      seen.push(`week ${key}`);
      return HttpResponse.json(summary('week', key, '2026-11-30', 7));
    }),
    http.get(`${API}/summary/day/:key`, ({ params }) => {
      const key = String(params.key);
      seen.push(`day ${key}`);
      return HttpResponse.json(summary('day', key, key, 1));
    }),
    http.get(`${API}/summary/income-trend`, ({ request }) => {
      const end = new URL(request.url).searchParams.get('end') ?? '';
      seen.push(`trend ${end}`);
      return HttpResponse.json(
        trend(end, [stream(1, 'Salary', Array<number>(12).fill(185000))]),
      );
    }),
  );
  return seen;
}

describe('ReportsPage', () => {
  it('shows totals and budget vs spent for the period in the URL', async () => {
    serve();
    renderWithRouter(<ReportsPage />, '/reports?period=month&key=2026-12');
    expect(
      await screen.findByRole('heading', { name: 'December 2026' }),
    ).toBeInTheDocument();
    expect(await screen.findByTestId('total-income')).toHaveTextContent(
      money(200000),
    );
    expect(screen.getByTestId('total-expense')).toHaveTextContent(money(60000));
    expect(screen.getByTestId('total-net')).toHaveTextContent(money(140000));
    const budget = screen.getByTestId('period-budget');
    expect(budget).toHaveTextContent(money(60000));
    expect(budget).toHaveTextContent(money(100000));
    expect(budget).toHaveTextContent(`${money(40000)} left`);
    expect(within(budget).getByRole('progressbar')).toHaveAttribute(
      'aria-valuenow',
      '60',
    );
  });

  it('breaks spending down by category, largest first, with shares', async () => {
    serve();
    renderWithRouter(<ReportsPage />, '/reports?period=month&key=2026-12');
    const table = await screen.findByRole('table', { name: /by category/i });
    const rows = within(table).getAllByRole('row').slice(1);
    expect(rows).toHaveLength(2);
    expect(rows[0]).toHaveTextContent('Trips');
    expect(rows[0]).toHaveTextContent(money(45000));
    expect(rows[0]).toHaveTextContent('75%');
    expect(rows[1]).toHaveTextContent('Food');
  });

  it('moves to the next and previous period', async () => {
    const seen = serve();
    const { router } = renderWithRouter(
      <ReportsPage />,
      '/reports?period=month&key=2026-12',
    );
    await screen.findByTestId('total-income');
    await userEvent.click(screen.getByRole('button', { name: /next month/i }));
    expect(
      await screen.findByRole('heading', { name: 'January 2027' }),
    ).toBeInTheDocument();
    expect(router.state.location.search).toMatchObject({
      period: 'month',
      key: '2027-01',
    });
    await userEvent.click(
      screen.getByRole('button', { name: /previous month/i }),
    );
    await userEvent.click(
      screen.getByRole('button', { name: /previous month/i }),
    );
    await screen.findByRole('heading', { name: 'November 2026' });
    await waitFor(() => expect(seen).toContain('month 2026-11'));
  });

  it('switches between day, week and month', async () => {
    const seen = serve();
    renderWithRouter(<ReportsPage />, '/reports?period=month&key=2026-12');
    await screen.findByTestId('total-income');
    await userEvent.click(screen.getByRole('radio', { name: 'Week' }));
    await waitFor(() =>
      expect(seen.some((s) => s.startsWith('week 2026-W'))).toBe(true),
    );
    expect(screen.getByRole('radio', { name: 'Week' })).toBeChecked();
    await userEvent.click(screen.getByRole('radio', { name: 'Day' }));
    await waitFor(() =>
      expect(seen.some((s) => s.startsWith('day 2026-'))).toBe(true),
    );
  });

  it('shows the daily series as a table for week and month, not for a day', async () => {
    serve();
    renderWithRouter(<ReportsPage />, '/reports?period=week&key=2026-W49');
    const table = await screen.findByRole('table', { name: /daily spending/i });
    const rows = within(table).getAllByRole('row').slice(1);
    expect(rows).toHaveLength(7);
    expect(rows[0]).toHaveTextContent(money(60000));
    expect(rows[0]).toHaveTextContent(money(3225));
  });

  it('has no daily series for a single day', async () => {
    serve();
    renderWithRouter(<ReportsPage />, '/reports?period=day&key=2026-12-15');
    await screen.findByTestId('total-income');
    expect(
      screen.queryByRole('heading', { name: /daily spending/i }),
    ).not.toBeInTheDocument();
  });

  it('shows the income trend up to the month shown', async () => {
    const seen = serve();
    renderWithRouter(<ReportsPage />, '/reports?period=month&key=2026-12');
    expect(
      await screen.findByRole('table', { name: 'Income by stream' }),
    ).toBeInTheDocument();
    expect(seen).toContain('trend 2026-12');
    await userEvent.click(
      screen.getByRole('button', { name: /previous month/i }),
    );
    await waitFor(() => expect(seen).toContain('trend 2026-11'));
  });

  it.each(['week&key=2026-W49', 'day&key=2026-12-15'])(
    'has no income trend for %s',
    async (period) => {
      const seen = serve();
      renderWithRouter(<ReportsPage />, `/reports?period=${period}`);
      await screen.findByTestId('total-income');
      expect(screen.queryByText('Income by stream')).not.toBeInTheDocument();
      expect(seen.filter((s) => s.startsWith('trend'))).toEqual([]);
    },
  );

  it('keeps the rest of the report when the income trend fails', async () => {
    serve();
    server.use(
      http.get(`${API}/summary/income-trend`, () =>
        HttpResponse.json(
          { type: 'about:blank', title: 'Error', status: 500 },
          { status: 500 },
        ),
      ),
    );
    renderWithRouter(<ReportsPage />, '/reports?period=month&key=2026-12');
    expect(
      await screen.findByRole('button', { name: 'Try again' }),
    ).toBeInTheDocument();
    expect(await screen.findByTestId('total-income')).toHaveTextContent(
      money(200000),
    );
  });

  it('says when there is no budget and no spending by category', async () => {
    serve();
    server.use(
      http.get(`${API}/summary/month/:key`, () =>
        HttpResponse.json(
          summary('month', '2026-12', '2026-12-01', 31, {
            budget: eur(0),
            remaining: eur(0),
            percent: 0,
            expense: eur(0),
            spent: eur(0),
            byCategory: [],
          }),
        ),
      ),
    );
    renderWithRouter(<ReportsPage />, '/reports?period=month&key=2026-12');
    expect(await screen.findByText(/no budget set/i)).toBeInTheDocument();
    expect(screen.getByText(/no spending in this period/i)).toBeInTheDocument();
  });
});
