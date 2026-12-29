import type { Schemas } from '@kakeibo/api-client';
import { formatMoney } from '@kakeibo/shared';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { Toaster } from '@/components/ui/sonner';
import { API, server } from '@/test/server';
import { eur, renderWithApi } from '@/test/utils';
import { GoalsPage } from './GoalsPage';
import { japan } from './goalFixtures';

const money = (cents: number) => formatMoney(cents).replace(/\s/g, ' ');

const car: Schemas['Goal'] = {
  ...japan,
  id: 'eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee',
  name: 'Old car',
  deadline: undefined,
  requiredPerMonth: undefined,
  saved: eur(10000),
  remaining: eur(490000),
  percent: 2,
  archivedAt: '2026-12-10T00:00:00Z',
};

function serve(over: Partial<Schemas['Dashboard']> = {}) {
  const calls: string[] = [];
  let goals = [japan, car];
  server.use(
    http.get(`${API}/goals`, ({ request }) => {
      const all =
        new URL(request.url).searchParams.get('includeArchived') === 'true';
      return HttpResponse.json({
        items: all ? goals : goals.filter((g) => !g.archivedAt),
      });
    }),
    http.get(`${API}/dashboard`, () =>
      HttpResponse.json({
        today: '2026-12-15',
        incomeBar: {
          month: '2026-12',
          received: eur(0),
          expected: eur(0),
          capacity: eur(0),
          spent: eur(0),
          remaining: eur(0),
          percent: 0,
          status: 'ok',
        },
        safeToSpendToday: eur(0),
        netWorth: eur(1000000),
        allocatedToGoals: eur(135000),
        freeMoney: eur(865000),
        monthBudget: {
          effective: eur(0),
          spent: eur(0),
          remaining: eur(0),
          percent: 0,
          status: 'ok',
        },
        upcomingRecurring: [],
        ...over,
      }),
    ),
    http.patch(`${API}/goals/:id`, async ({ params, request }) => {
      const body = (await request.json()) as { archived?: boolean };
      calls.push(
        `patch ${String(params.id)} archived=${String(body.archived)}`,
      );
      goals = goals.map((g) =>
        g.id === params.id
          ? {
              ...g,
              archivedAt: body.archived ? '2026-12-15T00:00:00Z' : undefined,
            }
          : g,
      );
      return HttpResponse.json(goals.find((g) => g.id === params.id));
    }),
    http.delete(`${API}/goals/:id`, ({ params }) => {
      calls.push(`delete ${String(params.id)}`);
      goals = goals.filter((g) => g.id !== params.id);
      return new HttpResponse(null, { status: 204 });
    }),
  );
  return calls;
}

function renderPage() {
  return renderWithApi(
    <>
      <GoalsPage />
      <Toaster />
    </>,
  );
}

describe('GoalsPage', () => {
  it('shows progress for each active goal and the allocated/free split', async () => {
    serve();
    renderPage();
    const card = await screen.findByRole('article', { name: 'Japan move' });
    expect(card).toHaveTextContent(money(125000));
    expect(card).toHaveTextContent(money(500000));
    expect(card).toHaveTextContent('25%');
    expect(card).toHaveTextContent(`${money(53572)} a month`);
    expect(card).toHaveTextContent('Wed, 30 Jun 2027');
    expect(within(card).getByRole('progressbar')).toHaveAttribute(
      'aria-valuenow',
      '25',
    );
    expect(
      screen.queryByRole('article', { name: 'Old car' }),
    ).not.toBeInTheDocument();
    expect(await screen.findByTestId('goals-allocated')).toHaveTextContent(
      money(135000),
    );
    expect(screen.getByTestId('goals-free')).toHaveTextContent(money(865000));
  });

  it('shows archived goals on request, with withdraw only', async () => {
    serve();
    renderPage();
    await screen.findByRole('article', { name: 'Japan move' });
    await userEvent.click(screen.getByLabelText('Show archived'));
    const card = await screen.findByRole('article', { name: 'Old car' });
    expect(within(card).getByText('Archived')).toBeInTheDocument();
    expect(
      within(card).queryByRole('button', { name: /add money/i }),
    ).not.toBeInTheDocument();
    expect(
      within(card).getByRole('button', { name: /withdraw/i }),
    ).toBeInTheDocument();
  });

  it('archives a goal', async () => {
    const calls = serve();
    renderPage();
    const card = await screen.findByRole('article', { name: 'Japan move' });
    await userEvent.click(
      within(card).getByRole('button', { name: 'Archive Japan move' }),
    );
    await waitFor(() =>
      expect(calls).toEqual([`patch ${japan.id} archived=true`]),
    );
    await waitFor(() =>
      expect(
        screen.queryByRole('article', { name: 'Japan move' }),
      ).not.toBeInTheDocument(),
    );
  });

  it('deletes a goal after confirming', async () => {
    const calls = serve();
    renderPage();
    const card = await screen.findByRole('article', { name: 'Japan move' });
    await userEvent.click(
      within(card).getByRole('button', { name: 'Delete Japan move' }),
    );
    const dialog = await screen.findByRole('dialog');
    await userEvent.click(
      within(dialog).getByRole('button', { name: 'Delete' }),
    );
    await waitFor(() => expect(calls).toEqual([`delete ${japan.id}`]));
  });

  it('opens the contribution dialog from a card', async () => {
    serve();
    renderPage();
    const card = await screen.findByRole('article', { name: 'Japan move' });
    await userEvent.click(
      within(card).getByRole('button', { name: /add money/i }),
    );
    const dialog = await screen.findByRole('dialog');
    expect(
      within(dialog).getByRole('radio', { name: 'Add money' }),
    ).toBeChecked();
  });

  it('says when there are no goals', async () => {
    server.use(
      http.get(`${API}/goals`, () => HttpResponse.json({ items: [] })),
      http.get(`${API}/dashboard`, () => HttpResponse.error()),
    );
    renderPage();
    expect(await screen.findByText(/no goals yet/i)).toBeInTheDocument();
  });
});

it('shows the tax reserve next to free money only when there is one', async () => {
  serve({ taxReserve: eur(41250), freeMoney: eur(823750) });
  const { unmount } = renderPage();
  expect(await screen.findByTestId('goals-tax-reserve')).toHaveTextContent(
    money(41250),
  );
  expect(screen.getByTestId('goals-free')).toHaveTextContent(money(823750));
  unmount();

  serve();
  renderPage();
  await screen.findByTestId('goals-free');
  expect(screen.queryByTestId('goals-tax-reserve')).not.toBeInTheDocument();
});
