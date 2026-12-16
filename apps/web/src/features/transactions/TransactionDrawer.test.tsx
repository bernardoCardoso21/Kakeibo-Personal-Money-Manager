import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { delay, http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { API, server } from '@/test/server';
import { bank1, bank2, eur, food, renderWithApi, salary } from '@/test/utils';
import { TransactionDrawer } from './TransactionDrawer';

beforeEach(() => {
  server.use(
    http.get(`${API}/sources`, () =>
      HttpResponse.json({ items: [bank1, bank2] }),
    ),
    http.get(`${API}/categories`, ({ request }) => {
      const kind = new URL(request.url).searchParams.get('kind');
      const items =
        kind === 'income'
          ? [salary]
          : kind === 'expense'
            ? [food]
            : [food, salary];
      return HttpResponse.json({ items });
    }),
  );
});

async function ready() {
  await screen.findByRole('option', { name: 'Bank 2' });
}

describe('TransactionDrawer', () => {
  it('creates an expense', async () => {
    let body: unknown;
    server.use(
      http.post(`${API}/transactions`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json({ id: 't' }, { status: 201 });
      }),
    );
    const onOpenChange = vi.fn();
    renderWithApi(<TransactionDrawer open onOpenChange={onOpenChange} />);
    await ready();
    await screen.findByRole('option', { name: 'Food' });
    await userEvent.type(screen.getByLabelText('Amount'), '12,50');
    fireEvent.change(screen.getByLabelText('Date'), {
      target: { value: '2026-12-14' },
    });
    await userEvent.selectOptions(screen.getByLabelText('Source'), 'Bank 1');
    await userEvent.selectOptions(screen.getByLabelText('Category'), 'Food');
    await userEvent.type(screen.getByLabelText('Note'), 'Lunch');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(body).toEqual({
      type: 'expense',
      amount: eur(1250),
      date: '2026-12-14',
      sourceId: bank1.id,
      categoryId: food.id,
      note: 'Lunch',
    });
  });

  it('validates required fields without calling the API', async () => {
    let called = false;
    server.use(
      http.post(`${API}/transactions`, () => {
        called = true;
        return HttpResponse.json({});
      }),
    );
    renderWithApi(<TransactionDrawer open onOpenChange={() => {}} />);
    await ready();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(
      await screen.findByText('Enter a valid amount, like 12,50'),
    ).toBeInTheDocument();
    expect(screen.getAllByText('Required').length).toBeGreaterThanOrEqual(2);
    expect(called).toBe(false);
  });

  it('creates an extra income that raises the budget by default', async () => {
    let body: unknown;
    server.use(
      http.post(`${API}/transactions`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json({ id: 't' }, { status: 201 });
      }),
    );
    renderWithApi(<TransactionDrawer open onOpenChange={() => {}} />);
    await ready();
    await userEvent.click(screen.getByRole('tab', { name: 'Income' }));
    await screen.findByRole('option', { name: 'Salary' });
    await userEvent.type(screen.getByLabelText('Amount'), '200');
    fireEvent.change(screen.getByLabelText('Date'), {
      target: { value: '2026-12-14' },
    });
    await userEvent.selectOptions(screen.getByLabelText('Source'), 'Bank 1');
    await userEvent.selectOptions(screen.getByLabelText('Category'), 'Salary');
    await userEvent.click(screen.getByLabelText('Extra'));
    expect(screen.getByLabelText("Raises this month's budget")).toBeChecked();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(body).toBeDefined());
    expect(body).toMatchObject({
      type: 'income',
      amount: eur(20000),
      incomeKind: 'extra',
      addsToBudget: true,
      categoryId: salary.id,
    });
  });

  it('requires an income kind', async () => {
    renderWithApi(<TransactionDrawer open onOpenChange={() => {}} />);
    await ready();
    await userEvent.click(screen.getByRole('tab', { name: 'Income' }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(
      await screen.findByText('Choose regular or extra'),
    ).toBeInTheDocument();
  });

  it('creates a transfer and refuses the same source on both sides', async () => {
    let body: unknown;
    server.use(
      http.post(`${API}/transfers`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json({ id: 't' }, { status: 201 });
      }),
    );
    renderWithApi(<TransactionDrawer open onOpenChange={() => {}} />);
    await ready();
    await userEvent.click(screen.getByRole('tab', { name: 'Transfer' }));
    await userEvent.type(screen.getByLabelText('Amount'), '100');
    fireEvent.change(screen.getByLabelText('Date'), {
      target: { value: '2026-12-14' },
    });
    await userEvent.selectOptions(screen.getByLabelText('From'), 'Bank 1');
    await userEvent.selectOptions(screen.getByLabelText('To'), 'Bank 1');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(
      await screen.findByText('Choose a different source'),
    ).toBeInTheDocument();
    expect(body).toBeUndefined();
    await userEvent.selectOptions(screen.getByLabelText('To'), 'Bank 2');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(body).toBeDefined());
    expect(body).toMatchObject({
      fromSourceId: bank1.id,
      toSourceId: bank2.id,
      amount: eur(10000),
      date: '2026-12-14',
    });
  });

  it('edits an expense: the type is fixed, amount and source change', async () => {
    let body: unknown;
    server.use(
      http.patch(`${API}/transactions/t1`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json({ id: 't1' });
      }),
    );
    const tx = {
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
    renderWithApi(
      <TransactionDrawer open onOpenChange={() => {}} transaction={tx} />,
    );
    await ready();
    expect(screen.queryByRole('tab')).not.toBeInTheDocument();
    await waitFor(() =>
      expect(screen.getByLabelText('Source')).toHaveValue(bank1.id),
    );
    expect(screen.getByLabelText('Amount')).toHaveValue('12,50');
    const amount = screen.getByLabelText('Amount');
    await userEvent.clear(amount);
    await userEvent.type(amount, '10');
    await userEvent.selectOptions(screen.getByLabelText('Source'), 'Bank 2');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(body).toBeDefined());
    expect(body).toMatchObject({
      amount: eur(1000),
      sourceId: bank2.id,
      categoryId: food.id,
    });
  });

  it('keeps the category of an edited transaction when categories load late', async () => {
    server.use(
      http.get(`${API}/categories`, async () => {
        await delay(300);
        return HttpResponse.json({ items: [food] });
      }),
    );
    const tx = {
      id: 't4',
      type: 'expense' as const,
      amount: eur(500),
      date: '2026-12-01',
      sourceId: bank1.id,
      categoryId: food.id,
      addsToBudget: false,
      createdAt: '2026-12-01T00:00:00Z',
      updatedAt: '2026-12-01T00:00:00Z',
    };
    renderWithApi(
      <TransactionDrawer open onOpenChange={() => {}} transaction={tx} />,
    );
    await waitFor(() =>
      expect(screen.getByLabelText('Category')).toHaveValue(food.id),
    );
  });

  it('still shows the source of a transaction whose source was archived', async () => {
    const archived = { ...bank2, archivedAt: '2026-12-02T00:00:00Z' };
    server.use(
      http.get(`${API}/sources`, ({ request }) => {
        const all =
          new URL(request.url).searchParams.get('includeArchived') === 'true';
        return HttpResponse.json({ items: all ? [bank1, archived] : [bank1] });
      }),
    );
    const tx = {
      id: 't3',
      type: 'expense' as const,
      amount: eur(500),
      date: '2026-12-01',
      sourceId: archived.id,
      categoryId: food.id,
      addsToBudget: false,
      createdAt: '2026-12-01T00:00:00Z',
      updatedAt: '2026-12-01T00:00:00Z',
    };
    renderWithApi(
      <TransactionDrawer open onOpenChange={() => {}} transaction={tx} />,
    );
    await screen.findByRole('option', { name: 'Bank 2' });
    await waitFor(() =>
      expect(screen.getByLabelText('Source')).toHaveValue(archived.id),
    );
  });
});

describe('TransactionDrawer defaults for a new entry', () => {
  async function saveExpense(sourceName: string) {
    server.use(
      http.post(`${API}/transactions`, () =>
        HttpResponse.json({ id: 't' }, { status: 201 }),
      ),
    );
    const onOpenChange = vi.fn();
    const view = renderWithApi(
      <TransactionDrawer open onOpenChange={onOpenChange} />,
    );
    await ready();
    await screen.findByRole('option', { name: 'Food' });
    await userEvent.type(screen.getByLabelText('Amount'), '3,80');
    await userEvent.selectOptions(screen.getByLabelText('Source'), sourceName);
    await userEvent.selectOptions(screen.getByLabelText('Category'), 'Food');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    view.unmount();
  }

  it('starts on the amount', async () => {
    renderWithApi(<TransactionDrawer open onOpenChange={() => {}} />);
    await ready();
    await waitFor(() => expect(screen.getByLabelText('Amount')).toHaveFocus());
  });

  it('prefills the source and category used last for that type', async () => {
    await saveExpense('Bank 2');
    renderWithApi(<TransactionDrawer open onOpenChange={() => {}} />);
    await ready();
    await screen.findByRole('option', { name: 'Food' });
    expect(screen.getByLabelText('Source')).toHaveValue(bank2.id);
    await waitFor(() =>
      expect(screen.getByLabelText('Category')).toHaveValue(food.id),
    );
  });

  it('does not carry an expense category over to income', async () => {
    await saveExpense('Bank 2');
    renderWithApi(<TransactionDrawer open onOpenChange={() => {}} />);
    await ready();
    await userEvent.click(screen.getByRole('tab', { name: 'Income' }));
    await screen.findByRole('option', { name: 'Salary' });
    expect(screen.getByLabelText('Category')).toHaveValue('');
  });

  it('ignores a remembered source that is no longer listed', async () => {
    await saveExpense('Bank 2');
    server.use(
      http.get(`${API}/sources`, () => HttpResponse.json({ items: [bank1] })),
    );
    renderWithApi(<TransactionDrawer open onOpenChange={() => {}} />);
    await screen.findByRole('option', { name: 'Bank 1' });
    expect(screen.getByLabelText('Source')).toHaveValue('');
  });

  it('saves with Enter from the amount once source and category are filled in', async () => {
    await saveExpense('Bank 2');
    let posted = false;
    server.use(
      http.post(`${API}/transactions`, () => {
        posted = true;
        return HttpResponse.json({ id: 't' }, { status: 201 });
      }),
    );
    const onOpenChange = vi.fn();
    renderWithApi(<TransactionDrawer open onOpenChange={onOpenChange} />);
    await ready();
    await waitFor(() =>
      expect(screen.getByLabelText('Category')).toHaveValue(food.id),
    );
    await userEvent.type(screen.getByLabelText('Amount'), '2,00{Enter}');
    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(posted).toBe(true);
  });

  it('ignores a remembered category that is no longer listed', async () => {
    await saveExpense('Bank 2');
    server.use(
      http.get(`${API}/categories`, () =>
        HttpResponse.json({
          items: [
            {
              ...food,
              id: 'cccccccc-cccc-4ccc-8ccc-cccccccccccc',
              name: 'Groceries',
            },
          ],
        }),
      ),
    );
    renderWithApi(<TransactionDrawer open onOpenChange={() => {}} />);
    await screen.findByRole('option', { name: 'Groceries' });
    expect(screen.getByLabelText('Category')).toHaveValue('');
  });
});
