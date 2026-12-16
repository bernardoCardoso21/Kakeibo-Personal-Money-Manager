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

  it('offers edit for expenses, incomes and transfers but not adjustments', async () => {
    await renderWithApi(
      <TransactionsList today={today} onEdit={jest.fn()} />,
      routes({
        'GET /transactions': () => ({
          items: [
            transaction('t2', { type: 'income', categoryId: undefined }),
            transaction('t3', { type: 'transfer', toSourceId: 's2' }),
            transaction('t4', { type: 'adjustment' }),
          ],
        }),
      }),
    );
    const actions = async (id: string) =>
      (await screen.findByTestId(`tx-${id}`)).props.accessibilityActions.map(
        (a: { name: string }) => a.name,
      );
    expect(await actions('t2')).toEqual(['edit', 'delete']);
    expect(await actions('t3')).toEqual(['edit', 'delete']);
    expect(await actions('t4')).toEqual(['delete']);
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

  it('filters by text, category, source, dates and amount', async () => {
    const { api } = await renderWithApi(
      <TransactionsList today={today} onEdit={jest.fn()} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Filters' }),
    );
    await fireEvent.changeText(screen.getByLabelText('Search'), 'lunch');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Category Food' }),
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Source Bank' }));
    await fireEvent.changeText(
      screen.getByLabelText('From (YYYY-MM-DD)'),
      '2026-12-01',
    );
    await fireEvent.changeText(
      screen.getByLabelText('To (YYYY-MM-DD)'),
      '2026-12-15',
    );
    await fireEvent.changeText(screen.getByLabelText('Min amount'), '5');
    await fireEvent.changeText(screen.getByLabelText('Max amount'), '50,50');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Apply filters' }),
    );
    await waitFor(() =>
      expect(api.calls.at(-1)?.query).toMatchObject({
        q: 'lunch',
        categoryId: 'food',
        sourceId: 's1',
        from: '2026-12-01',
        to: '2026-12-15',
        minCents: '500',
        maxCents: '5050',
      }),
    );
  });

  it('clears the filters', async () => {
    const { api } = await renderWithApi(
      <TransactionsList today={today} onEdit={jest.fn()} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Filters' }),
    );
    await fireEvent.changeText(screen.getByLabelText('Search'), 'lunch');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Apply filters' }),
    );
    await waitFor(() => expect(api.calls.at(-1)?.query.q).toBe('lunch'));
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Filters' }),
    );
    await fireEvent.press(
      screen.getByRole('button', { name: 'Clear filters' }),
    );
    await waitFor(() => expect(api.calls.at(-1)?.query.q).toBeUndefined());
  });

  it('rejects an invalid date without filtering', async () => {
    const { api } = await renderWithApi(
      <TransactionsList today={today} onEdit={jest.fn()} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Filters' }),
    );
    await fireEvent.changeText(
      screen.getByLabelText('From (YYYY-MM-DD)'),
      '2026-13-40',
    );
    await fireEvent.press(
      screen.getByRole('button', { name: 'Apply filters' }),
    );
    expect(await screen.findByText('Enter a valid date')).toBeOnTheScreen();
    expect(api.calls.some((c) => c.query.from === '2026-13-40')).toBe(false);
  });
});
