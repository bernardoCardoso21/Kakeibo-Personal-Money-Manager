import type { Schemas } from '@kakeibo/api-client';
import { formatMoney, todayLocal } from '@kakeibo/shared';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { Toaster } from '@/components/ui/sonner';
import { API, server } from '@/test/server';
import { eur, food, renderWithApi, salary } from '@/test/utils';
import { BudgetsPage } from './BudgetsPage';
import {
  groceries,
  hobbies,
  oldCar,
  oldGym,
  oldHobby,
  trips,
} from './namedBudgetFixtures';

type NamedBudget = Schemas['NamedBudget'];

const money = (cents: number) => formatMoney(cents).replace(/\s/g, ' ');

const problem = (status: number, detail: string) =>
  HttpResponse.json(
    { type: 'about:blank', title: 'Error', status, detail },
    { status, headers: { 'Content-Type': 'application/problem+json' } },
  );

const otherPeriods: Record<string, Partial<NamedBudget>> = {
  '2026-12-20': {
    from: '2026-12-07',
    to: '2026-12-20',
    spent: eur(2000),
    remaining: eur(13000),
    percent: 13.3,
  },
  '2027-01-04': {
    from: '2027-01-04',
    to: '2027-01-17',
    spent: eur(0),
    remaining: eur(15000),
    percent: 0,
  },
};

function serve(initial: NamedBudget[] = [groceries, hobbies, oldCar]) {
  let budgets = initial;
  const dates: (string | null)[] = [];
  const lists: string[] = [];
  const posts: unknown[] = [];
  const patches: { id: string; body: Record<string, unknown> }[] = [];
  const deletes: string[] = [];
  server.use(
    http.get(`${API}/budgets/:month`, ({ params }) =>
      HttpResponse.json({
        month: params.month,
        base: eur(150000),
        baseSource: 'set',
        extra: eur(0),
        effective: eur(150000),
      }),
    ),
    http.get(`${API}/summary/:kind/:key`, ({ params }) =>
      HttpResponse.json({
        period: { ...params, start: '2026-12-14', end: '2026-12-14' },
        income: eur(0),
        expense: eur(0),
        net: eur(0),
        budget: eur(5000),
        spent: eur(0),
        remaining: eur(5000),
        percent: 0,
        status: 'ok',
        byCategory: [],
        byDay: [],
      }),
    ),
    http.get(`${API}/categories`, ({ request }) => {
      const query = new URL(request.url).searchParams;
      const kind = query.get('kind');
      return HttpResponse.json({
        items: [food, trips, oldHobby, oldGym, salary].filter(
          (c) =>
            (!kind || c.kind === kind) &&
            (query.get('includeArchived') === 'true' || !c.archivedAt),
        ),
      });
    }),
    http.get(`${API}/named-budgets`, ({ request }) => {
      const all =
        new URL(request.url).searchParams.get('includeArchived') === 'true';
      lists.push(all ? 'all' : 'active');
      return HttpResponse.json({
        items: all ? budgets : budgets.filter((b) => !b.archivedAt),
      });
    }),
    http.get(`${API}/named-budgets/:id`, ({ params, request }) => {
      const date = new URL(request.url).searchParams.get('date');
      dates.push(date);
      const budget = budgets.find((b) => b.id === params.id);
      if (!budget) return problem(404, 'Budget not found');
      return HttpResponse.json({ ...budget, ...otherPeriods[date ?? ''] });
    }),
    http.post(`${API}/named-budgets`, async ({ request }) => {
      posts.push(await request.json());
      return HttpResponse.json(groceries, { status: 201 });
    }),
    http.patch(`${API}/named-budgets/:id`, async ({ params, request }) => {
      const id = String(params.id);
      const body = (await request.json()) as Record<string, unknown>;
      patches.push({ id, body });
      const { archived, ...fields } = body;
      budgets = budgets.map((b) => {
        if (b.id !== id) return b;
        if (archived !== undefined) {
          return {
            ...b,
            archivedAt: archived ? '2026-12-15T00:00:00Z' : undefined,
          };
        }
        const next = { ...b, ...fields };
        return next.period === 'month'
          ? {
              ...next,
              intervalWeeks: undefined,
              startWeek: undefined,
              from: '2026-12-01',
              to: '2026-12-31',
            }
          : next;
      });
      return HttpResponse.json(budgets.find((b) => b.id === id));
    }),
    http.delete(`${API}/named-budgets/:id`, ({ params }) => {
      deletes.push(String(params.id));
      budgets = budgets.filter((b) => b.id !== params.id);
      return new HttpResponse(null, { status: 204 });
    }),
  );
  return {
    dates,
    lists,
    posts,
    patches,
    deletes,
    remaining: () => budgets,
    deleteElsewhere: (id: string) => {
      budgets = budgets.filter((b) => b.id !== id);
    },
  };
}

function renderPage() {
  return renderWithApi(
    <>
      <BudgetsPage />
      <Toaster />
    </>,
  );
}

const findCard = (name: string) => screen.findByRole('article', { name });
const click = (name: string, scope: HTMLElement = document.body) =>
  userEvent.click(within(scope).getByRole('button', { name }));

async function openNewBudget() {
  await screen.findByRole('article', { name: 'Groceries' });
  await click('New budget');
  return screen.findByRole('dialog', { name: 'New budget' });
}

async function fill(dialog: HTMLElement, label: string, value: string) {
  const input = within(dialog).getByLabelText(label);
  await userEvent.clear(input);
  await userEvent.type(input, value);
}

describe('named budgets', () => {
  it('shows each budget with its categories, period and progress', async () => {
    serve();
    renderPage();
    const card = await findCard('Groceries');
    await waitFor(() => expect(card).toHaveTextContent('Every 2 weeks · Food'));
    expect(card).toHaveTextContent('21 Dec 2026 – 3 Jan 2027');
    expect(card).toHaveTextContent(`${money(11250)} of ${money(15000)}`);
    expect(card).toHaveTextContent('75%');
    expect(card).toHaveTextContent(`${money(3750)} left`);
    expect(card).toHaveTextContent('On track');
    const meter = within(card).getByRole('progressbar');
    expect(meter).toHaveAttribute('aria-valuenow', '75');
    expect(meter.firstElementChild).toHaveClass('bg-status-good');
  });

  it('says how far over a budget is, in words and colour', async () => {
    serve();
    renderPage();
    const card = await findCard('Hobbies');
    await waitFor(() =>
      expect(card).toHaveTextContent('Yearly · Trips, Old hobby'),
    );
    expect(card).toHaveTextContent('107%');
    expect(card).toHaveTextContent(`over by ${money(4000)}`);
    expect(card).toHaveTextContent('Over budget');
    expect(within(card).getByRole('progressbar').firstElementChild).toHaveClass(
      'bg-status-critical',
    );
  });

  it('does not call a budget over when exactly all of it is spent', async () => {
    serve([
      {
        ...groceries,
        spent: eur(15000),
        remaining: eur(0),
        percent: 100,
        status: 'over',
      },
    ]);
    renderPage();
    const card = await findCard('Groceries');
    expect(card).toHaveTextContent(`${money(0)} left`);
    expect(card).toHaveTextContent('All spent');
    expect(card).not.toHaveTextContent('Over budget');
  });

  it('pages one budget without moving the others', async () => {
    const { dates } = serve();
    renderPage();
    const card = await findCard('Groceries');
    await click('Previous period of Groceries');
    await waitFor(() => expect(card).toHaveTextContent('7–20 Dec 2026'));
    expect(card).toHaveTextContent(`${money(2000)} of`);
    expect(dates).toEqual(['2026-12-20']);
    expect(await findCard('Hobbies')).toHaveTextContent('2026');
  });

  it('pages forward from the day after the period', async () => {
    const { dates } = serve();
    renderPage();
    const card = await findCard('Groceries');
    await click('Next period of Groceries');
    await waitFor(() => expect(card).toHaveTextContent('4–17 Jan 2027'));
    expect(dates).toEqual(['2027-01-04']);
  });

  it('reports a period that fails to load and returns to the current one', async () => {
    serve();
    server.use(
      http.get(`${API}/named-budgets/:id`, () => problem(500, 'Server down')),
    );
    renderPage();
    const card = await findCard('Groceries');
    await click('Previous period of Groceries');
    expect(await within(card).findByRole('alert')).toHaveTextContent(
      'Server down',
    );
    await click('Back to current period', card);
    expect(within(card).queryByRole('alert')).not.toBeInTheDocument();
    expect(card).toHaveTextContent('21 Dec 2026 – 3 Jan 2027');
    expect(
      within(card).getByRole('button', {
        name: 'Previous period of Groceries',
      }),
    ).toHaveFocus();
  });

  it('keeps the paging buttons when a period fails, so the same one can be retried', async () => {
    serve();
    let failing = true;
    server.use(
      http.get(`${API}/named-budgets/:id`, () =>
        failing ? problem(500, 'Server down') : undefined,
      ),
    );
    renderPage();
    const card = await findCard('Groceries');
    const previous = within(card).getByRole('button', {
      name: 'Previous period of Groceries',
    });
    await userEvent.click(previous);
    const alert = await within(card).findByRole('alert');
    expect(previous).toBeInTheDocument();
    expect(previous).toHaveFocus();
    expect(
      previous.compareDocumentPosition(alert) &
        Node.DOCUMENT_POSITION_FOLLOWING,
    ).toBeTruthy();
    expect(within(card).queryByRole('progressbar')).not.toBeInTheDocument();

    failing = false;
    await userEvent.keyboard('{Enter}');
    await waitFor(() => expect(card).toHaveTextContent('7–20 Dec 2026'));
    expect(within(card).queryByRole('alert')).not.toBeInTheDocument();
  });

  it('removes a budget deleted elsewhere when it is paged, without an error', async () => {
    const { deleteElsewhere } = serve();
    renderPage();
    const card = await findCard('Groceries');
    const alerts: (string | null)[] = [];
    const observer = new MutationObserver(() =>
      card
        .querySelectorAll('[role=alert]')
        .forEach((alert) => alerts.push(alert.textContent)),
    );
    observer.observe(card, { childList: true, subtree: true });
    deleteElsewhere(groceries.id);
    await click('Previous period of Groceries');
    await waitFor(() => expect(card).not.toBeInTheDocument());
    observer.disconnect();
    expect(alerts).toEqual([]);
    expect(await findCard('Hobbies')).toBeInTheDocument();
  });

  it('returns to the current period when the period is changed', async () => {
    const { patches } = serve();
    renderPage();
    const card = await findCard('Groceries');
    await click('Previous period of Groceries');
    await waitFor(() => expect(card).toHaveTextContent('7–20 Dec 2026'));

    await click('Edit Groceries');
    const dialog = await screen.findByRole('dialog', { name: 'Edit budget' });
    await userEvent.selectOptions(
      within(dialog).getByLabelText('Repeats'),
      'Monthly',
    );
    await click('Save', dialog);

    await waitFor(() => expect(card).toHaveTextContent('December 2026'));
    expect(card).toHaveTextContent(`${money(11250)} of`);
    expect(patches).toEqual([
      {
        id: groceries.id,
        body: {
          name: 'Groceries',
          amount: eur(15000),
          categoryIds: [food.id],
          period: 'month',
        },
      },
    ]);
    await waitFor(() =>
      expect(
        screen.getByRole('button', { name: 'Edit Groceries' }),
      ).toHaveFocus(),
    );
  });

  it('keeps the viewed period when something else is edited', async () => {
    serve();
    renderPage();
    const card = await findCard('Groceries');
    await click('Previous period of Groceries');
    await waitFor(() => expect(card).toHaveTextContent('7–20 Dec 2026'));
    await click('Edit Groceries');
    const dialog = await screen.findByRole('dialog', { name: 'Edit budget' });
    await fill(dialog, 'Amount', '200');
    await click('Save', dialog);
    await waitFor(() => expect(card).toHaveTextContent(`of ${money(20000)}`));
    expect(card).toHaveTextContent('7–20 Dec 2026');
  });

  it('creates a budget that repeats every two weeks', async () => {
    const { posts } = serve();
    renderPage();
    const dialog = await openNewBudget();
    await fill(dialog, 'Name', 'Eating out');
    await fill(dialog, 'Amount', '80,50');
    await userEvent.click(within(dialog).getByLabelText('Food'));
    await userEvent.click(within(dialog).getByLabelText('Trips'));
    await userEvent.selectOptions(
      within(dialog).getByLabelText('Repeats'),
      'Weekly',
    );
    expect(within(dialog).getByLabelText('Start date')).toHaveValue(
      todayLocal(),
    );
    await fill(dialog, 'Number of weeks', '2');
    await fill(dialog, 'Start date', '2026-12-23');
    await click('Save', dialog);
    await waitFor(() =>
      expect(posts).toEqual([
        {
          name: 'Eating out',
          amount: eur(8050),
          categoryIds: [food.id, trips.id],
          period: 'weeks',
          intervalWeeks: 2,
          startWeek: '2026-12-21',
        },
      ]),
    );
    await waitFor(() =>
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument(),
    );
  });

  it('creates monthly budgets by default, without the weeks fields', async () => {
    const { posts } = serve();
    renderPage();
    const dialog = await openNewBudget();
    const repeats = within(dialog).getByLabelText('Repeats');
    expect(repeats).toHaveDisplayValue('Monthly');
    await userEvent.selectOptions(repeats, 'Weekly');
    await fill(dialog, 'Number of weeks', '3');
    await userEvent.selectOptions(repeats, 'Monthly');
    expect(
      within(dialog).queryByLabelText('Number of weeks'),
    ).not.toBeInTheDocument();
    expect(
      within(dialog).queryByLabelText('Start date'),
    ).not.toBeInTheDocument();
    await fill(dialog, 'Name', 'Eating out');
    await fill(dialog, 'Amount', '80');
    await userEvent.click(within(dialog).getByLabelText('Food'));
    await click('Save', dialog);
    await waitFor(() =>
      expect(posts).toEqual([
        {
          name: 'Eating out',
          amount: eur(8000),
          categoryIds: [food.id],
          period: 'month',
        },
      ]),
    );
  });

  it('explains what is missing instead of saving', async () => {
    const { posts } = serve();
    renderPage();
    const dialog = await openNewBudget();
    await fill(dialog, 'Name', 'Eating out');
    await fill(dialog, 'Amount', '80');
    await click('Save', dialog);
    expect(
      await within(dialog).findByText('Choose at least one category'),
    ).toBeInTheDocument();
    expect(
      within(dialog).getByRole('group', { name: 'Categories' }),
    ).toHaveAccessibleDescription('Choose at least one category');
    expect(posts).toEqual([]);
  });

  it('shows a name conflict and stays open', async () => {
    serve();
    server.use(
      http.post(`${API}/named-budgets`, () =>
        problem(409, 'A budget with this name already exists'),
      ),
    );
    renderPage();
    const dialog = await openNewBudget();
    await fill(dialog, 'Name', 'Groceries');
    await fill(dialog, 'Amount', '80');
    await userEvent.click(within(dialog).getByLabelText('Food'));
    await click('Save', dialog);
    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      'A budget with this name already exists',
    );
    expect(within(dialog).getByLabelText('Name')).toHaveValue('Groceries');
  });

  it('keeps an archived category that is already in the budget', async () => {
    const { patches } = serve();
    renderPage();
    await findCard('Hobbies');
    await click('Edit Hobbies');
    const dialog = await screen.findByRole('dialog', { name: 'Edit budget' });
    expect(
      await within(dialog).findByLabelText('Old hobby (archived)'),
    ).toBeChecked();
    expect(within(dialog).getByLabelText('Trips')).toBeChecked();
    expect(within(dialog).getByLabelText('Food')).not.toBeChecked();
    expect(within(dialog).queryByLabelText(/Old gym/)).not.toBeInTheDocument();
    expect(within(dialog).queryByLabelText('Salary')).not.toBeInTheDocument();
    await click('Save', dialog);
    await waitFor(() =>
      expect(patches).toEqual([
        {
          id: hobbies.id,
          body: {
            name: 'Hobbies',
            amount: eur(60000),
            categoryIds: [trips.id, oldHobby.id],
            period: 'year',
          },
        },
      ]),
    );
  });

  it('archives a budget', async () => {
    const { patches } = serve();
    renderPage();
    await findCard('Groceries');
    await click('Archive Groceries');
    await waitFor(() =>
      expect(
        screen.queryByRole('article', { name: 'Groceries' }),
      ).not.toBeInTheDocument(),
    );
    expect(patches).toEqual([{ id: groceries.id, body: { archived: true } }]);
    expect(
      screen.getByRole('heading', { name: 'Named budgets' }),
    ).toHaveFocus();
  });

  it('keeps focus on the button when an archived budget stays visible', async () => {
    serve();
    renderPage();
    await userEvent.click(await screen.findByLabelText('Show archived'));
    await findCard('Old car');
    await click('Archive Groceries');
    await waitFor(() =>
      expect(
        screen.getByRole('button', { name: 'Restore Groceries' }),
      ).toHaveFocus(),
    );
  });

  it('shows archived budgets on request and restores one', async () => {
    const { lists, patches } = serve();
    renderPage();
    await findCard('Groceries');
    expect(
      screen.queryByRole('article', { name: 'Old car' }),
    ).not.toBeInTheDocument();
    expect(lists).toEqual(['active']);
    await userEvent.click(screen.getByLabelText('Show archived'));
    const card = await findCard('Old car');
    expect(lists).toEqual(['active', 'all']);
    expect(within(card).getByText('Archived')).toBeInTheDocument();
    await click('Restore Old car');
    await waitFor(() =>
      expect(within(card).queryByText('Archived')).not.toBeInTheDocument(),
    );
    expect(patches).toEqual([{ id: oldCar.id, body: { archived: false } }]);
  });

  it('keeps the cards and their periods while archived budgets load', async () => {
    const { remaining } = serve();
    renderPage();
    const card = await findCard('Groceries');
    await click('Previous period of Groceries');
    await waitFor(() => expect(card).toHaveTextContent('7–20 Dec 2026'));

    let release = () => {};
    const held = new Promise<void>((resolve) => (release = resolve));
    server.use(
      http.get(`${API}/named-budgets`, async () => {
        await held;
        return HttpResponse.json({ items: remaining() });
      }),
    );
    await userEvent.click(screen.getByLabelText('Show archived'));
    expect(card).toBeInTheDocument();
    release();
    await findCard('Old car');
    expect(card).toBeInTheDocument();
    expect(card).toHaveTextContent('7–20 Dec 2026');
  });

  it('says why a budget cannot be restored', async () => {
    serve();
    server.use(
      http.patch(`${API}/named-budgets/:id`, () =>
        problem(409, 'A budget with this name already exists'),
      ),
    );
    renderPage();
    await findCard('Groceries');
    await userEvent.click(screen.getByLabelText('Show archived'));
    await findCard('Old car');
    await click('Restore Old car');
    expect(
      await screen.findByText('A budget with this name already exists'),
    ).toBeInTheDocument();
  });

  it('deletes a budget after confirming, with no error while it goes away', async () => {
    const { dates, deletes, remaining } = serve();
    renderPage();
    await findCard('Groceries');
    await userEvent.click(screen.getByLabelText('Show archived'));
    const card = await findCard('Old car');
    await click('Previous period of Old car');
    await waitFor(() => expect(dates).toEqual(['2025-12-31']));

    let release = () => {};
    const held = new Promise<void>((resolve) => (release = resolve));
    server.use(
      http.get(`${API}/named-budgets`, async () => {
        await held;
        return HttpResponse.json({ items: remaining() });
      }),
    );
    await click('Delete Old car');
    const dialog = await screen.findByRole('dialog', {
      name: 'Delete budget?',
    });
    expect(dialog).toHaveTextContent(
      'Only the budget is removed. Your transactions stay.',
    );
    expect(deletes).toEqual([]);
    await click('Delete', dialog);
    await waitFor(() => expect(deletes).toEqual([oldCar.id]));
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(card).toBeInTheDocument();
    expect(within(card).queryByText('Budget not found')).toBeNull();
    release();
    await waitFor(() => expect(card).not.toBeInTheDocument());
    await waitFor(() =>
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument(),
    );
    expect(deletes).toEqual([oldCar.id]);
    expect(dates).toEqual(['2025-12-31']);
    await waitFor(() =>
      expect(
        screen.getByRole('heading', { name: 'Named budgets' }),
      ).toHaveFocus(),
    );
  });

  it('returns to the delete button when deleting is cancelled or fails', async () => {
    serve();
    server.use(
      http.delete(`${API}/named-budgets/:id`, () =>
        problem(500, 'Server down'),
      ),
    );
    renderPage();
    await userEvent.click(await screen.findByLabelText('Show archived'));
    await findCard('Old car');
    for (const choice of ['Cancel', 'Delete']) {
      await click('Delete Old car');
      await click(choice, await screen.findByRole('dialog'));
      await waitFor(() =>
        expect(
          screen.getByRole('button', { name: 'Delete Old car' }),
        ).toHaveFocus(),
      );
    }
  });

  it('says when there are no named budgets', async () => {
    serve([]);
    renderPage();
    expect(await screen.findByText('No named budgets yet')).toBeInTheDocument();
  });

  it('points to archived budgets when they are hidden and nothing else is there', async () => {
    serve([oldCar]);
    renderPage();
    expect(await screen.findByText('No named budgets yet')).toBeInTheDocument();
    expect(
      screen.getByText(/turn on “Show archived” to see any archived ones/),
    ).toBeInTheDocument();
    await userEvent.click(screen.getByLabelText('Show archived'));
    expect(await findCard('Old car')).toBeInTheDocument();
  });

  it('does not point to archived budgets when they are already shown', async () => {
    serve([]);
    renderPage();
    await userEvent.click(await screen.findByLabelText('Show archived'));
    expect(await screen.findByText('No named budgets yet')).toBeInTheDocument();
    expect(screen.queryByText(/turn on “Show archived”/)).toBeNull();
  });

  it('says when the budgets cannot be loaded', async () => {
    serve();
    server.use(
      http.get(`${API}/named-budgets`, () => problem(500, 'Server down')),
    );
    renderPage();
    expect(await screen.findByRole('alert')).toHaveTextContent('Server down');
  });

  it('keeps the overall budget and its month switcher under Overall', async () => {
    serve();
    renderPage();
    const overall = screen.getByRole('region', { name: 'Overall' });
    const input = await screen.findByLabelText(/monthly budget/i);
    expect(overall).toContainElement(input);
    await waitFor(() => expect(input).toHaveValue('1500,00'));
    expect(
      within(overall).getByRole('button', { name: 'Previous month' }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole('region', { name: 'Named budgets' }),
    ).toContainElement(await findCard('Groceries'));
  });
});
