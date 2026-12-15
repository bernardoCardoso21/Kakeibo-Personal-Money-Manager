import type { Schemas } from '@kakeibo/api-client';
import { formatMoney as fmt } from '@kakeibo/shared';
import { render, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { eur } from '@/test/utils';
import { IncomeBar } from './IncomeBar';

// toHaveTextContent collapses non-breaking spaces into plain ones.
const money = (cents: number) => fmt(cents).replace(/\s/g, ' ');

const bar = (
  over: Partial<Schemas['IncomeBar']> = {},
): Schemas['IncomeBar'] => ({
  month: '2026-12',
  received: eur(150000),
  expected: eur(50000),
  capacity: eur(200000),
  spent: eur(40000),
  remaining: eur(160000),
  percent: 20,
  status: 'ok',
  ...over,
});

describe('IncomeBar', () => {
  it('labels spent, capacity and remaining', () => {
    render(<IncomeBar bar={bar()} />);
    expect(screen.getByTestId('income-spent')).toHaveTextContent(money(40000));
    expect(screen.getByTestId('income-capacity')).toHaveTextContent(
      money(200000),
    );
    expect(screen.getByTestId('income-remaining')).toHaveTextContent(
      `${money(160000)} left`,
    );
  });

  it('lists received and expected in the legend', () => {
    render(<IncomeBar bar={bar()} />);
    const legend = screen.getByRole('list', { name: /legend/i });
    expect(
      within(legend).getByText(/received/i).parentElement,
    ).toHaveTextContent(money(150000));
    expect(
      within(legend).getByText(/expected/i).parentElement,
    ).toHaveTextContent(money(50000));
  });

  it('leaves expected out of the legend when nothing is expected', () => {
    render(
      <IncomeBar bar={bar({ expected: eur(0), capacity: eur(150000) })} />,
    );
    const legend = screen.getByRole('list', { name: /legend/i });
    expect(within(legend).queryByText(/expected/i)).not.toBeInTheDocument();
  });

  it('describes the whole bar for screen readers', () => {
    render(<IncomeBar bar={bar()} />);
    const img = screen.getByRole('img');
    const label = img.getAttribute('aria-label') ?? '';
    expect(label).toContain(fmt(40000));
    expect(label).toContain(fmt(150000));
    expect(label).toContain(fmt(50000));
    expect(label).toContain(fmt(160000));
    expect(label).toMatch(/20%/);
  });

  it.each([
    ['ok', /on track/i],
    ['warning', /near the limit/i],
    ['over', /over income/i],
  ] as const)('names the %s status in text', (status, text) => {
    render(<IncomeBar bar={bar({ status })} />);
    expect(screen.getByTestId('income-status')).toHaveTextContent(text);
    expect(screen.getByTestId('income-bar')).toHaveAttribute(
      'data-status',
      status,
    );
  });

  it('shows the amount over when spending passes capacity', () => {
    render(
      <IncomeBar
        bar={bar({
          spent: eur(250000),
          remaining: eur(-50000),
          percent: 125,
          status: 'over',
        })}
      />,
    );
    expect(screen.getByTestId('income-remaining')).toHaveTextContent(
      `${money(50000)} over`,
    );
  });
});
