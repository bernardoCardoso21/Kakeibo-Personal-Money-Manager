import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Toaster } from '@/components/ui/sonner';
import { downloadBlob } from '@/lib/download';
import { API, server } from '@/test/server';
import { bank1, bank2, eur, food, renderWithRouter } from '@/test/utils';
import { TransactionsPage } from './TransactionsPage';

vi.mock('@/lib/download', () => ({ downloadBlob: vi.fn() }));
afterEach(() => vi.mocked(downloadBlob).mockClear());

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
  return renderWithRouter(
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
      await screen.findByRole('button', { name: /^Lunch/ }),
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
      await screen.findByRole('button', { name: /^Delete Lunch/ }),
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
      await screen.findByLabelText('Search notes and categories'),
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

  it('leads each row with the note, and with the category when there is none', async () => {
    server.use(
      http.get(`${API}/transactions`, () =>
        HttpResponse.json({
          items: [expense, { ...expense, id: 't3', note: undefined }],
        }),
      ),
    );
    renderPage();
    const lunch = await screen.findByRole('button', { name: /^Lunch/ });
    expect(lunch).toHaveTextContent(/Food · Bank 1/);
    expect(
      screen.getByRole('button', { name: /^Food Bank 1/ }),
    ).toBeInTheDocument();
  });

  it('shows what was spent on each day next to its heading', async () => {
    const income = {
      ...expense,
      id: 't4',
      type: 'income' as const,
      amount: eur(100000),
      incomeKind: 'regular' as const,
    };
    server.use(
      http.get(`${API}/transactions`, () =>
        HttpResponse.json({
          items: [
            expense,
            { ...expense, id: 't5', amount: eur(300) },
            income,
            transfer,
            { ...expense, id: 't6', date: '2026-12-13', amount: eur(999) },
          ],
        }),
      ),
    );
    renderPage();
    const day14 = await screen.findByRole('region', { name: /14 December/ });
    expect(day14).toHaveTextContent(/Spent 15,50\s€/);
    const day13 = screen.getByRole('region', { name: /13 December/ });
    expect(day13).toHaveTextContent(/Spent 9,99\s€/);
  });

  it('leaves out the total of the last day while more pages are to load', async () => {
    server.use(
      http.get(`${API}/transactions`, () =>
        HttpResponse.json({
          items: [
            { ...expense, id: 't7', date: '2026-12-12' },
            { ...expense, date: '2026-12-11' },
          ],
          nextCursor: 'c',
        }),
      ),
    );
    renderPage();
    const day12 = await screen.findByRole('region', { name: /12 December/ });
    expect(day12).toHaveTextContent(/Spent 12,50\s€/);
    expect(
      screen.getByRole('region', { name: /11 December/ }),
    ).not.toHaveTextContent(/Spent/);
  });

  it('shows spent, received and net for the whole date range', async () => {
    const seen: Array<string | null> = [];
    server.use(
      http.get(`${API}/transactions`, ({ request }) => {
        const params = new URL(request.url).searchParams;
        seen.push(params.get('categoryId'));
        return HttpResponse.json({
          items: [expense],
          nextCursor: 'c',
          totals: params.get('categoryId')
            ? { spent: eur(2050), received: eur(0) }
            : { spent: eur(32000), received: eur(120000) },
        });
      }),
    );
    renderPage();
    await screen.findByRole('button', { name: /^Lunch/ });
    expect(screen.queryByRole('status', { name: 'Range total' })).toBeNull();

    fireEvent.change(screen.getByLabelText('From'), {
      target: { value: '2026-12-01' },
    });
    const total = await screen.findByRole('status', { name: 'Range total' });
    expect(total).toHaveTextContent(/Spent 320,00\s€/);
    expect(total).toHaveTextContent(
      /Received 1200,00\s€|Received 1\.200,00\s€/,
    );
    expect(total).toHaveTextContent(/Net \+880,00\s€/);

    fireEvent.change(screen.getByLabelText('Category'), {
      target: { value: food.id },
    });
    await waitFor(() =>
      expect(
        screen.getByRole('status', { name: 'Range total' }),
      ).toHaveTextContent(/Spent 20,50\s€/),
    );
    const filtered = screen.getByRole('status', { name: 'Range total' });
    expect(filtered).not.toHaveTextContent(/Received/);
    expect(filtered).toHaveTextContent(/Net -20,50\s€/);
    expect(seen).toContain(food.id);
  });

  it('links to the import page', async () => {
    server.use(
      http.get(`${API}/transactions`, () => HttpResponse.json({ items: [] })),
    );
    renderPage();
    expect(await screen.findByRole('link', { name: 'Import' })).toHaveAttribute(
      'href',
      '/import',
    );
  });

  it('exports the transactions of the active filters', async () => {
    let query: Record<string, string> = {};
    server.use(
      http.get(`${API}/transactions`, () => HttpResponse.json({ items: [] })),
      http.get(`${API}/transactions/export`, ({ request }) => {
        query = Object.fromEntries(new URL(request.url).searchParams);
        return new HttpResponse('date;type', {
          headers: { 'Content-Type': 'text/csv' },
        });
      }),
    );
    renderPage();
    await screen.findByRole('option', { name: 'Bank 2' });
    await userEvent.selectOptions(screen.getByLabelText('Type'), 'expense');
    await userEvent.selectOptions(screen.getByLabelText('Source'), 'Bank 2');
    fireEvent.change(screen.getByLabelText('From'), {
      target: { value: '2026-12-01' },
    });
    fireEvent.change(screen.getByLabelText('Search notes and categories'), {
      target: { value: ' box ' },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Export CSV' }));
    await waitFor(() => expect(downloadBlob).toHaveBeenCalledTimes(1));
    expect(query).toEqual({
      type: 'expense',
      sourceId: bank2.id,
      from: '2026-12-01',
      q: 'box',
    });
    expect(vi.mocked(downloadBlob).mock.calls[0]?.[1]).toBe(
      'kakeibo-transactions.csv',
    );
  });

  it('says when the export fails', async () => {
    server.use(
      http.get(`${API}/transactions`, () => HttpResponse.json({ items: [] })),
      http.get(`${API}/transactions/export`, () =>
        HttpResponse.json(
          { title: 'Error', status: 500, detail: 'The export failed.' },
          { status: 500 },
        ),
      ),
    );
    renderPage();
    await userEvent.click(
      await screen.findByRole('button', { name: 'Export CSV' }),
    );
    expect(await screen.findByText('The export failed.')).toBeInTheDocument();
    expect(downloadBlob).not.toHaveBeenCalled();
  });
});
