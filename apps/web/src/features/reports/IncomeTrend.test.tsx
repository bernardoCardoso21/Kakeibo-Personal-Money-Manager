import type { Schemas } from '@kakeibo/api-client';
import { formatMoney } from '@kakeibo/shared';
import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { API, server } from '@/test/server';
import { eur, renderWithApi } from '@/test/utils';
import { IncomeTrend } from './IncomeTrend';
import { stream, trend } from './trendFixtures';

const money = (cents: number) => formatMoney(cents).replace(/\s/g, ' ');

function serve(body: Schemas['IncomeTrend']) {
  server.use(
    http.get(`${API}/summary/income-trend`, () => HttpResponse.json(body)),
  );
}

const cards = stream(1, 'Cardmarket sales', [0, 1500, 3000], {
  average: eur(750),
  changePercent: 100,
});
const salary = stream(2, 'Salary', [185000, 185000, 180000], {
  average: eur(185000),
  changePercent: -2.7,
});
const fresh = stream(3, 'Metafy', [0, 0, 900]);

describe('IncomeTrend', () => {
  it('lists each stream, largest first, with total, average and change', async () => {
    serve(trend('2026-12', [cards, salary, fresh], 3));
    renderWithApi(<IncomeTrend end="2026-12" />);
    const table = await screen.findByRole('table', {
      name: 'Income by stream',
    });
    const rows = within(table).getAllByRole('row').slice(1);
    expect(rows).toHaveLength(3);
    expect(rows[0]).toHaveTextContent('Salary');
    expect(rows[0]).toHaveTextContent(money(550000));
    expect(rows[0]).toHaveTextContent(money(185000));
    expect(rows[0]).toHaveTextContent('\u22123% shrinking');
    expect(rows[1]).toHaveTextContent('Cardmarket sales');
    expect(rows[1]).toHaveTextContent('+100% growing');
    expect(rows[2]).toHaveTextContent('Metafy');
    expect(rows[2]).toHaveTextContent('—');
    expect(rows[2]).toHaveTextContent('Nothing to compare');
    expect(screen.getByText('Oct 2026 – Dec 2026')).toBeInTheDocument();
  });

  it('has every month as text', async () => {
    serve(trend('2026-12', [cards, salary], 3));
    renderWithApi(<IncomeTrend end="2026-12" />);
    await userEvent.click(await screen.findByText('Show months as table'));
    const table = screen.getByRole('table', { name: 'Income by month' });
    const rows = within(table).getAllByRole('row');
    expect(rows).toHaveLength(4);
    expect(rows[0]).toHaveTextContent('Cardmarket sales');
    expect(rows[2]).toHaveTextContent('Nov 2026');
    expect(rows[2]).toHaveTextContent(money(1500));
    expect(rows[2]).toHaveTextContent(money(185000));
    expect(rows[0]).toHaveTextContent('Total');
    expect(rows[2]).toHaveTextContent(money(186500));
  });

  it('says when there is no income', async () => {
    serve(trend('2026-12', []));
    renderWithApi(<IncomeTrend end="2026-12" />);
    expect(
      await screen.findByText('No income in these 12 months.'),
    ).toBeInTheDocument();
    expect(screen.queryByRole('table')).not.toBeInTheDocument();
    expect(screen.queryByRole('list')).not.toBeInTheDocument();
  });

  it('shows an error with a way to try again', async () => {
    server.use(
      http.get(`${API}/summary/income-trend`, () =>
        HttpResponse.json(
          { type: 'about:blank', title: 'Error', status: 500 },
          { status: 500 },
        ),
      ),
    );
    renderWithApi(<IncomeTrend end="2026-12" />);
    expect(screen.getByText('Loading…')).toBeInTheDocument();
    const again = await screen.findByRole('button', { name: 'Try again' });
    serve(trend('2026-12', [salary], 3));
    await userEvent.click(again);
    expect(
      await screen.findByRole('table', { name: 'Income by stream' }),
    ).toBeInTheDocument();
  });
});
