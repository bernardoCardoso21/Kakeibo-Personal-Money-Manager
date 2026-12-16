import { formatMoney } from '@kakeibo/shared';
import { render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import DailyChart from './DailyChart';

const eur = (amountCents: number) => ({
  amountCents,
  currency: 'EUR' as const,
});

describe('DailyChart', () => {
  it('offers the daily amounts as a table for screen readers', () => {
    render(
      <DailyChart
        days={[
          {
            date: '2026-12-01',
            income: eur(0),
            expense: eur(1250),
            budget: eur(6000),
          },
          {
            date: '2026-12-02',
            income: eur(0),
            expense: eur(0),
            budget: eur(6000),
          },
        ]}
      />,
    );
    const table = screen.getByRole('table', { name: 'Daily spending' });
    const [header, first, second] = within(table).getAllByRole('row');
    expect(within(table).getAllByRole('row')).toHaveLength(3);
    expect(
      within(header!)
        .getAllByRole('columnheader')
        .map((c) => c.textContent),
    ).toEqual(['Day', 'Spent', 'Daily budget']);
    expect(within(first!).getByRole('rowheader')).toHaveTextContent('1 Dec');
    expect(first).toHaveTextContent(formatMoney(1250));
    expect(first).toHaveTextContent(formatMoney(6000));
    expect(second).toHaveTextContent(formatMoney(0));
  });

  it('leaves out the budget column when there is no budget', () => {
    render(
      <DailyChart
        days={[
          {
            date: '2026-12-01',
            income: eur(0),
            expense: eur(500),
            budget: eur(0),
          },
        ]}
      />,
    );
    const table = screen.getByRole('table', { name: 'Daily spending' });
    expect(
      within(table)
        .getAllByRole('columnheader')
        .map((c) => c.textContent),
    ).toEqual(['Day', 'Spent']);
  });
});
