import type { Schemas } from '@kakeibo/api-client';
import { formatMoney } from '@kakeibo/shared';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { Toaster } from '@/components/ui/sonner';
import { API, server } from '@/test/server';
import { bank1, eur, food, renderWithApi, salary } from '@/test/utils';
import { RecurringPage } from './RecurringPage';

const money = (cents: number) => formatMoney(cents).replace(/\s/g, ' ');

const rule = (
  id: string,
  over: Partial<Schemas['RecurringRule']> = {},
): Schemas['RecurringRule'] => ({
  id,
  type: 'expense',
  amount: eur(1399),
  sourceId: bank1.id,
  categoryId: food.id,
  note: 'Netflix',
  frequency: 'monthly',
  interval: 1,
  dayOfMonth: 15,
  startDate: '2026-12-15',
  nextRunDate: '2027-01-15',
  paused: false,
  createdAt: '2026-12-01T00:00:00Z',
  updatedAt: '2026-12-01T00:00:00Z',
  ...over,
});

function serve(rules: Schemas['RecurringRule'][]) {
  const calls: string[] = [];
  let items = rules;
  server.use(
    http.get(`${API}/sources`, () => HttpResponse.json({ items: [bank1] })),
    http.get(`${API}/categories`, () =>
      HttpResponse.json({ items: [food, salary] }),
    ),
    http.get(`${API}/recurring`, () => HttpResponse.json({ items })),
    http.get(`${API}/recurring/upcoming`, () =>
      HttpResponse.json({
        items: [
          {
            ruleId: 'r1',
            date: '2027-01-15',
            type: 'expense',
            amount: eur(1399),
            sourceId: bank1.id,
            categoryId: food.id,
            note: 'Netflix',
          },
        ],
      }),
    ),
    http.post(`${API}/recurring/:id/pause`, ({ params }) => {
      calls.push(`pause ${String(params.id)}`);
      items = items.map((r) =>
        r.id === params.id ? { ...r, paused: true } : r,
      );
      return HttpResponse.json(items.find((r) => r.id === params.id));
    }),
    http.delete(`${API}/recurring/:id`, ({ params }) => {
      calls.push(`delete ${String(params.id)}`);
      items = items.filter((r) => r.id !== params.id);
      return new HttpResponse(null, { status: 204 });
    }),
  );
  return calls;
}

function renderPage() {
  return renderWithApi(
    <>
      <RecurringPage />
      <Toaster />
    </>,
  );
}

describe('RecurringPage', () => {
  it('lists rules with schedule, amount, source and next run', async () => {
    serve([
      rule('r1'),
      rule('r2', {
        type: 'income',
        categoryId: salary.id,
        note: undefined,
        amount: eur(150000),
        incomeKind: 'regular',
        dayOfMonth: 25,
        paused: true,
      }),
    ]);
    renderPage();
    const list = await screen.findByRole('list', { name: /recurring rules/i });
    const items = within(list).getAllByRole('listitem');
    expect(items).toHaveLength(2);
    expect(items[0]).toHaveTextContent('Netflix');
    expect(items[0]).toHaveTextContent('Every month on day 15');
    expect(items[0]).toHaveTextContent(money(-1399));
    expect(items[0]).toHaveTextContent('Next Fri, 15 Jan');
    await waitFor(() => expect(items[0]).toHaveTextContent('Bank 1'));
    expect(items[1]).toHaveTextContent('Salary');
    expect(items[1]).toHaveTextContent(`+${money(150000)}`);
    expect(within(items[1]!).getByText('Paused')).toBeInTheDocument();
    expect(
      within(items[1]!).getByRole('button', { name: /resume/i }),
    ).toBeInTheDocument();
  });

  it('pauses a rule', async () => {
    const calls = serve([rule('r1')]);
    renderPage();
    await userEvent.click(
      await screen.findByRole('button', { name: 'Pause Netflix' }),
    );
    await waitFor(() => expect(calls).toEqual(['pause r1']));
    expect(
      await screen.findByRole('button', { name: 'Resume Netflix' }),
    ).toBeInTheDocument();
  });

  it('deletes a rule after confirming', async () => {
    const calls = serve([rule('r1')]);
    renderPage();
    await userEvent.click(
      await screen.findByRole('button', { name: 'Delete Netflix' }),
    );
    const dialog = await screen.findByRole('dialog');
    expect(dialog).toHaveTextContent(/already posted stay/i);
    await userEvent.click(
      within(dialog).getByRole('button', { name: 'Delete' }),
    );
    await waitFor(() => expect(calls).toEqual(['delete r1']));
    expect(
      await screen.findByText(/no recurring transactions yet/i),
    ).toBeInTheDocument();
  });

  it('shows the API message when resuming fails', async () => {
    serve([rule('r1', { paused: true })]);
    server.use(
      http.post(`${API}/recurring/:id/resume`, () =>
        HttpResponse.json(
          {
            type: 'about:blank',
            title: 'Conflict',
            status: 409,
            detail: 'category is archived',
          },
          { status: 409 },
        ),
      ),
    );
    renderPage();
    await userEvent.click(
      await screen.findByRole('button', { name: 'Resume Netflix' }),
    );
    expect(await screen.findByText('category is archived')).toBeInTheDocument();
  });

  it('lists the upcoming occurrences', async () => {
    serve([rule('r1')]);
    renderPage();
    const upcoming = await screen.findByRole('list', { name: /upcoming/i });
    expect(within(upcoming).getAllByRole('listitem')).toHaveLength(1);
    expect(upcoming).toHaveTextContent('Fri, 15 Jan');
  });
});
