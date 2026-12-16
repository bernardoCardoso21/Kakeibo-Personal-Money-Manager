import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { category, source, transaction } from '@/test/fixtures';
import { renderWithApi, type Route } from '@/test/render';
import { TransactionsList } from './TransactionsList';

const today = '2026-12-16';

const routes = (extra: Record<string, Route> = {}): Record<string, Route> => ({
  'GET /categories': () => ({ items: [category('food', 'Food', 1)] }),
  'GET /sources': () => ({ items: [source('s1', 'Bank')] }),
  'GET /transactions': () => ({
    items: [
      transaction('t1', { date: today, note: 'lunch' }),
      transaction('t2', {
        date: '2026-12-15',
        type: 'income',
        categoryId: undefined,
      }),
    ],
  }),
  ...extra,
});

describe('TransactionsList', () => {
  it('shows transactions under day headings', async () => {
    await renderWithApi(
      <TransactionsList today={today} onEdit={jest.fn()} />,
      routes(),
    );
    expect(await screen.findByText('Today')).toBeOnTheScreen();
    expect(screen.getByText('Yesterday')).toBeOnTheScreen();
    expect(screen.getByText('Food')).toBeOnTheScreen();
    expect(screen.getByText('Bank · lunch')).toBeOnTheScreen();
  });

  it('opens an expense for editing from the row action', async () => {
    const onEdit = jest.fn();
    await renderWithApi(
      <TransactionsList today={today} onEdit={onEdit} />,
      routes(),
    );
    const row = await screen.findByTestId('tx-t1');
    await fireEvent(row, 'accessibilityAction', {
      nativeEvent: { actionName: 'edit' },
    });
    expect(onEdit).toHaveBeenCalledWith('t1');
  });

  it('offers edit only for expenses', async () => {
    await renderWithApi(
      <TransactionsList today={today} onEdit={jest.fn()} />,
      routes(),
    );
    const income = await screen.findByTestId('tx-t2');
    expect(
      income.props.accessibilityActions.map((a: { name: string }) => a.name),
    ).toEqual(['delete']);
  });

  it('deletes a transaction and re-creates it on Undo', async () => {
    const { api } = await renderWithApi(
      <TransactionsList today={today} onEdit={jest.fn()} />,
      routes({
        'DELETE /transactions/t1': () => new Response(null, { status: 204 }),
        'POST /transactions': () => new Response('{}', { status: 201 }),
      }),
    );
    const row = await screen.findByTestId('tx-t1');
    await fireEvent(row, 'accessibilityAction', {
      nativeEvent: { actionName: 'delete' },
    });
    await fireEvent.press(await screen.findByRole('button', { name: 'Undo' }));
    await waitFor(() =>
      expect(api.calls.find((c) => c.method === 'POST')?.body).toMatchObject({
        type: 'expense',
        categoryId: 'food',
        note: 'lunch',
      }),
    );
    expect(api.calls.some((c) => c.method === 'DELETE')).toBe(true);
  });

  it('shows an empty state', async () => {
    await renderWithApi(
      <TransactionsList today={today} onEdit={jest.fn()} />,
      routes({ 'GET /transactions': () => ({ items: [] }) }),
    );
    expect(await screen.findByText('No transactions yet')).toBeOnTheScreen();
  });
});
