import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { API, server } from '@/test/server';
import { eur, renderWithApi } from '@/test/utils';
import { BudgetPanel } from './BudgetPanel';

const summary = (key: string, budget: number) => ({
  period: { kind: 'day', key, start: '2026-12-14', end: '2026-12-14' },
  income: eur(0),
  expense: eur(0),
  net: eur(0),
  budget: eur(budget),
  spent: eur(0),
  remaining: eur(budget),
  percent: 0,
  status: 'ok',
  byCategory: [],
  byDay: [],
});

function useBudgetHandlers(onPut?: (body: unknown) => void) {
  server.use(
    http.get(`${API}/budgets/2026-12`, () =>
      HttpResponse.json({
        month: '2026-12',
        base: eur(150000),
        baseSource: 'inherited',
        inheritedFrom: '2026-11',
        extra: eur(20000),
        effective: eur(170000),
      }),
    ),
    http.put(`${API}/budgets/2026-12`, async ({ request }) => {
      const body = await request.json();
      onPut?.(body);
      return HttpResponse.json({
        month: '2026-12',
        base: (body as { amount: ReturnType<typeof eur> }).amount,
        baseSource: 'set',
        extra: eur(20000),
        effective: eur(220000),
      });
    }),
    http.get(`${API}/summary/day/2026-12-14`, () =>
      HttpResponse.json(summary('2026-12-14', 5484)),
    ),
    http.get(`${API}/summary/week/2026-W51`, () =>
      HttpResponse.json(summary('2026-W51', 38387)),
    ),
  );
}

describe('BudgetPanel', () => {
  it('shows base, extra, effective and the derived day and week budgets', async () => {
    useBudgetHandlers();
    renderWithApi(<BudgetPanel month="2026-12" today="2026-12-14" />);
    expect(await screen.findByText(/1700,00\s€/)).toBeInTheDocument();
    expect(screen.getByText(/200,00\s€/)).toBeInTheDocument();
    expect(screen.getByText(/Inherited from 2026-11/)).toBeInTheDocument();
    expect(await screen.findByText(/54,84\s€/)).toBeInTheDocument();
    expect(await screen.findByText(/383,87\s€/)).toBeInTheDocument();
    await waitFor(() =>
      expect(screen.getByLabelText('Monthly budget')).toHaveValue('1500,00'),
    );
  });

  it('saves a new monthly budget in cents', async () => {
    let body: unknown;
    useBudgetHandlers((b) => (body = b));
    renderWithApi(<BudgetPanel month="2026-12" today="2026-12-14" />);
    const input = await screen.findByLabelText('Monthly budget');
    await waitFor(() => expect(input).toHaveValue('1500,00'));
    await userEvent.clear(input);
    await userEvent.type(input, '2000');
    await userEvent.click(screen.getByRole('button', { name: 'Save budget' }));
    await waitFor(() => expect(body).toEqual({ amount: eur(200000) }));
  });

  it('rejects a negative budget', async () => {
    useBudgetHandlers();
    renderWithApi(<BudgetPanel month="2026-12" today="2026-12-14" />);
    const input = await screen.findByLabelText('Monthly budget');
    await waitFor(() => expect(input).toHaveValue('1500,00'));
    await userEvent.clear(input);
    await userEvent.type(input, '-5');
    await userEvent.click(screen.getByRole('button', { name: 'Save budget' }));
    expect(
      await screen.findByText('Enter a valid amount, like 12,50'),
    ).toBeInTheDocument();
  });
});
