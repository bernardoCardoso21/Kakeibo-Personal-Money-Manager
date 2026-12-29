import type { Schemas } from '@kakeibo/api-client';
import { formatMoney } from '@kakeibo/shared';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { beforeAll, describe, expect, it } from 'vitest';
import { API, server } from '@/test/server';
import { bank1, food, renderWithRouter, salary } from '@/test/utils';
import { forecast, withoutProjection } from './forecastFixtures';
import { ForecastPage } from './ForecastPage';

const money = (cents: number) => formatMoney(cents).replace(/\s/g, ' ');

function serve(body: Schemas['Forecast']) {
  const seen: string[] = [];
  server.use(
    http.get(`${API}/forecast`, ({ request }) => {
      seen.push(new URL(request.url).searchParams.get('months') ?? '');
      return HttpResponse.json(body);
    }),
    http.get(`${API}/sources`, () => HttpResponse.json({ items: [bank1] })),
    http.get(`${API}/categories`, () =>
      HttpResponse.json({ items: [food, salary] }),
    ),
  );
  return seen;
}

const table = () => screen.findByRole('table', { name: 'Forecast by month' });

// The page loads the chart lazily, and its first import can outlast the default wait.
beforeAll(() => import('./ForecastChart').then(() => undefined));

describe('ForecastPage', () => {
  it('keeps committed and projected figures in separate, labelled columns', async () => {
    serve(forecast);
    renderWithRouter(<ForecastPage />, '/forecast');
    const t = await table();
    expect(
      within(t).getByRole('columnheader', { name: 'Committed' }),
    ).toBeInTheDocument();
    expect(
      within(t).getByRole('columnheader', { name: 'Projected (estimate)' }),
    ).toBeInTheDocument();
    const row = within(t).getByRole('row', { name: /Dec 2026/ });
    expect(
      within(row)
        .getAllByRole('cell')
        .map((c) => c.textContent?.replace(/\s/g, ' ')),
    ).toEqual([0, 4500, 11100, 22200, 495500, 484400].map(money));
  });

  it('names both lines in the chart, the projected one as an estimate', async () => {
    serve(forecast);
    renderWithRouter(<ForecastPage />, '/forecast');
    const legend = await screen.findByRole('list', { name: 'Chart legend' });
    expect(
      within(legend)
        .getAllByRole('listitem')
        .map((li) => li.textContent?.trim()),
    ).toEqual(['Committed only', 'With projection (estimate)']);
  });

  it('shows where both balances end and what the estimate is based on', async () => {
    serve(forecast);
    renderWithRouter(<ForecastPage />, '/forecast');
    await table();
    expect(screen.getByTestId('balance-today')).toHaveTextContent(
      money(500000),
    );
    expect(screen.getByTestId('balance-committed')).toHaveTextContent(
      money(680500),
    );
    expect(screen.getByTestId('balance-projected')).toHaveTextContent(
      money(569400),
    );
    const note = screen.getByTestId('projection-note');
    expect(note).toHaveTextContent('estimate');
    expect(note).toHaveTextContent('last 3 complete months');
    expect(note).toHaveTextContent(money(20000));
    expect(note).toHaveTextContent(money(70000));
  });

  it('lists the committed items of a month on demand', async () => {
    serve(forecast);
    renderWithRouter(<ForecastPage />, '/forecast');
    const december = await screen.findByText('Dec 2026 (1)');
    expect(screen.getByText('Christmas dinner')).not.toBeVisible();
    await userEvent.click(december);
    const list = screen.getByRole('list', { name: 'Committed in Dec 2026' });
    expect(list).toHaveTextContent('Christmas dinner');
    expect(list).toHaveTextContent('Sun, 20 Dec · Food · Bank 1');
    expect(list).toHaveTextContent(money(-4500));
    expect(list).not.toHaveTextContent('Recurring');

    await userEvent.click(screen.getByText('Jan 2027 (1)'));
    const january = screen.getByRole('list', { name: 'Committed in Jan 2027' });
    expect(january).toHaveTextContent('Salary');
    expect(january).toHaveTextContent('Recurring');
    expect(january).toHaveTextContent(`+${money(185000)}`);
    expect(screen.queryByText(/Feb 2027 \(/)).not.toBeInTheDocument();
  });

  it('hides the projection and says why without a complete month', async () => {
    serve(withoutProjection);
    renderWithRouter(<ForecastPage />, '/forecast');
    const t = await table();
    expect(within(t).queryByText(/Projected/)).not.toBeInTheDocument();
    expect(screen.queryByTestId('balance-projected')).not.toBeInTheDocument();
    const legend = await screen.findByRole('list', { name: 'Chart legend' });
    expect(within(legend).getAllByRole('listitem')).toHaveLength(1);
    expect(screen.queryByText(/With projection/)).not.toBeInTheDocument();
    expect(screen.getByTestId('projection-note')).toHaveTextContent(
      'No projection yet',
    );
    const row = within(t).getByRole('row', { name: /Dec 2026/ });
    expect(within(row).getAllByRole('cell')).toHaveLength(3);
  });

  it('says when nothing is committed', async () => {
    serve({
      ...forecast,
      months: forecast.months.map((m) => ({ ...m, items: [] })),
    });
    renderWithRouter(<ForecastPage />, '/forecast');
    expect(await screen.findByText(/Nothing committed/)).toBeInTheDocument();
  });

  it('keeps the number of months in the URL', async () => {
    const seen = serve(forecast);
    const { router } = renderWithRouter(<ForecastPage />, '/forecast');
    await table();
    expect(screen.getByRole('radio', { name: '6 months' })).toBeChecked();
    await userEvent.click(screen.getByRole('radio', { name: '12 months' }));
    await waitFor(() => expect(seen).toEqual(['6', '12']));
    expect(router.state.location.search).toEqual({ months: 12 });
    expect(screen.getByRole('radio', { name: '12 months' })).toBeChecked();
  });

  it.each(['?months=3', '?months=5', '?months=abc'])(
    'reads %s from the URL',
    async (query) => {
      const seen = serve(forecast);
      renderWithRouter(<ForecastPage />, `/forecast${query}`);
      await table();
      expect(seen).toEqual([query === '?months=3' ? '3' : '6']);
    },
  );

  it('shows an error with a way to try again', async () => {
    serve(forecast);
    server.use(
      http.get(
        `${API}/forecast`,
        () =>
          HttpResponse.json(
            { type: 'about:blank', title: 'Error', status: 500 },
            { status: 500 },
          ),
        { once: true },
      ),
    );
    renderWithRouter(<ForecastPage />, '/forecast');
    await userEvent.click(
      await screen.findByRole('button', { name: 'Try again' }),
    );
    expect(await table()).toBeInTheDocument();
  });
});
