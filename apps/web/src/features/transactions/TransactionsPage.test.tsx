import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it } from 'vitest';
import { Toaster } from '@/components/ui/sonner';
import { API, server } from '@/test/server';
import { bank1, bank2, eur, food, renderWithApi } from '@/test/utils';
import { TransactionsPage } from './TransactionsPage';

const expense = {
  id: 't1',
  type: 'expense' as const,
  amount: eur(1250),
  date: '2026-12-14',
  sourceId: bank1.id,
  categoryId: food.id,
  addsToBudget: false,
  note: 'Lunch',
  createdAt: '2026-12-14T00:00:00Z',
  updatedAt: '2026-12-14T00:00:00Z',
};

const transfer = {
  ...expense,
  id: 't2',
  type: 'transfer' as const,
  categoryId: undefined,
  toSourceId: bank2.id,
  note: undefined,
};

beforeEach(() => {
  server.use(
    http.get(`${API}/sources`, () =>
      HttpResponse.json({ items: [bank1, bank2] }),
    ),
    http.get(`${API}/categories`, () => HttpResponse.json({ items: [food] })),
  );
});

function renderPage() {
  return renderWithApi(
    <>
      <TransactionsPage />
      <Toaster />
    </>,
  );
}

describe('TransactionsPage', () => {
  it('groups by day and shows the signed amount', async () => {
    server.use(
      http.get(`${API}/transactions`, () =>
        HttpResponse.json({ items: [expense, transfer] }),
      ),
    );
    renderPage();
    expect(
      await screen.findByRole('button', { name: /^Food/ }),
    ).toBeInTheDocument();
    expect(screen.getByText(/-12,50\s€/)).toBeInTheDocument();
    expect(screen.getByText('Transfer')).toBeInTheDocument();
    expect(screen.getAllByRole('heading', { level: 2 })).toHaveLength(1);
  });

  it('deletes a transaction and restores it with Undo', async () => {
    let restored: unknown;
    let deleted = false;
    server.use(
      http.get(`${API}/transactions`, () =>
        HttpResponse.json({ items: deleted ? [] : [expense] }),
      ),
      http.delete(`${API}/transactions/t1`, () => {
        deleted = true;
        return new HttpResponse(null, { status: 204 });
      }),
      http.post(`${API}/transactions`, async ({ request }) => {
        restored = await request.json();
        deleted = false;
        return HttpResponse.json({ ...expense, id: 'new' }, { status: 201 });
      }),
    );
    renderPage();
    await userEvent.click(
      await screen.findByRole('button', { name: /^Delete Food/ }),
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Undo' }));
    await waitFor(() => expect(restored).toBeDefined());
    expect(restored).toEqual({
      type: 'expense',
      amount: eur(1250),
      date: '2026-12-14',
      sourceId: bank1.id,
      categoryId: food.id,
      note: 'Lunch',
    });
  });

  it('restores a deleted transfer through /transfers', async () => {
    let restored: unknown;
    server.use(
      http.get(`${API}/transactions`, () =>
        HttpResponse.json({ items: [transfer] }),
      ),
      http.delete(
        `${API}/transactions/t2`,
        () => new HttpResponse(null, { status: 204 }),
      ),
      http.post(`${API}/transfers`, async ({ request }) => {
        restored = await request.json();
        return HttpResponse.json({ ...transfer, id: 'new' }, { status: 201 });
      }),
    );
    renderPage();
    await userEvent.click(
      await screen.findByRole('button', { name: /^Delete Transfer/ }),
    );
    await userEvent.click(await screen.findByRole('button', { name: 'Undo' }));
    await waitFor(() => expect(restored).toBeDefined());
    expect(restored).toMatchObject({
      fromSourceId: bank1.id,
      toSourceId: bank2.id,
      amount: eur(1250),
    });
  });

  it('sends the debounced search text to the API', async () => {
    const seen: Array<string | null> = [];
    server.use(
      http.get(`${API}/transactions`, ({ request }) => {
        seen.push(new URL(request.url).searchParams.get('q'));
        return HttpResponse.json({ items: [] });
      }),
    );
    renderPage();
    await userEvent.type(
      screen.getByLabelText('Search notes and categories'),
      'box',
    );
    await waitFor(() => expect(seen).toContain('box'));
    expect(seen.filter((q) => q && q !== 'box')).toEqual([]);
    expect(
      await screen.findByText('No transactions match'),
    ).toBeInTheDocument();
  });

  it('loads the next page on demand', async () => {
    const second = { ...expense, id: 't9', note: 'Dinner' };
    server.use(
      http.get(`${API}/transactions`, ({ request }) =>
        new URL(request.url).searchParams.get('cursor')
          ? HttpResponse.json({ items: [second] })
          : HttpResponse.json({ items: [expense], nextCursor: 'c' }),
      ),
    );
    renderPage();
    await userEvent.click(
      await screen.findByRole('button', { name: 'Load more' }),
    );
    expect(await screen.findByText(/Dinner/)).toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: 'Load more' }),
    ).not.toBeInTheDocument();
  });
});
