import {
  fireEvent,
  screen,
  waitFor,
  within,
} from '@testing-library/react-native';
import { Alert } from 'react-native';
import * as Haptics from 'expo-haptics';
import { queryKeys } from '@kakeibo/shared';
import { dashboard, category, source, transaction } from '@/test/fixtures';
import { renderWithApi, type Route } from '@/test/render';
import { QuickAddForm } from './QuickAddForm';

jest.mock('expo-haptics', () => ({
  notificationAsync: jest.fn(),
  NotificationFeedbackType: { Success: 'success', Error: 'error' },
}));

const today = '2026-12-16';

const routes = (extra: Record<string, Route> = {}): Record<string, Route> => ({
  'GET /categories': () => ({
    items: [
      category('food', 'Food', 1),
      category('bills', 'Bills', 2),
      category('fun', 'Fun', 3),
      category('salary', 'Salary', 0, { kind: 'income' }),
    ],
  }),
  'GET /sources': () => ({
    items: [source('s1', 'Bank'), source('s2', 'Cash')],
  }),
  'GET /transactions': () => ({
    items: [
      transaction('t1', {
        categoryId: 'fun',
        sourceId: 's2',
        date: '2026-12-15',
      }),
      transaction('t2', {
        categoryId: 'fun',
        sourceId: 's1',
        date: '2026-12-10',
      }),
      transaction('t3', {
        categoryId: 'bills',
        sourceId: 's1',
        date: '2026-12-09',
      }),
    ],
  }),
  ...extra,
});

async function type(keys: string[]) {
  for (const key of keys) {
    await fireEvent.press(screen.getByRole('button', { name: key }));
  }
}

describe('QuickAddForm', () => {
  beforeEach(() => jest.clearAllMocks());

  it('saves an expense with the typed amount, the picked chip, the last-used source and today', async () => {
    const onSaved = jest.fn();
    const { api } = await renderWithApi(
      <QuickAddForm today={today} onSaved={onSaved} />,
      routes({
        'POST /transactions': () => new Response('{}', { status: 201 }),
      }),
    );
    await screen.findByRole('radio', { name: 'Fun' });
    await type(['1', '2', 'Decimal separator', '5']);
    expect(screen.getByLabelText('Amount')).toHaveTextContent('12,5 €');
    await fireEvent.press(screen.getByRole('radio', { name: 'Fun' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Save expense' }));
    await waitFor(() => expect(onSaved).toHaveBeenCalled());
    const post = api.calls.find((c) => c.method === 'POST');
    expect(post?.body).toEqual({
      type: 'expense',
      amount: { amountCents: 1250, currency: 'EUR' },
      categoryId: 'fun',
      sourceId: 's2',
      date: today,
    });
  });

  it('asks the API only for recent expenses', async () => {
    const { api } = await renderWithApi(
      <QuickAddForm today={today} onSaved={jest.fn()} />,
      routes(),
    );
    await screen.findByRole('radio', { name: 'Fun' });
    const list = api.calls.find((c) => c.path === '/transactions');
    expect(list?.query).toMatchObject({
      from: '2026-09-18',
      to: today,
      type: 'expense',
    });
  });

  it('lists expense category chips most used first', async () => {
    await renderWithApi(
      <QuickAddForm today={today} onSaved={jest.fn()} />,
      routes(),
    );
    await screen.findByRole('radio', { name: 'Fun' });
    const group = screen.getByTestId('chips-Category');
    expect(
      within(group)
        .getAllByRole('radio')
        .map((chip) => chip.props.accessibilityLabel),
    ).toEqual(['Fun', 'Bills', 'Food']);
  });

  it('keeps Save disabled until there is an amount and a category', async () => {
    await renderWithApi(
      <QuickAddForm today={today} onSaved={jest.fn()} />,
      routes(),
    );
    await screen.findByRole('radio', { name: 'Fun' });
    const save = () => screen.getByRole('button', { name: 'Save expense' });
    expect(save()).toBeDisabled();
    await fireEvent.press(screen.getByRole('radio', { name: 'Food' }));
    expect(save()).toBeDisabled();
    await type(['0']);
    expect(save()).toBeDisabled();
    await type(['7']);
    expect(save()).toBeEnabled();
  });

  it('lets the source and the date be changed', async () => {
    const { api } = await renderWithApi(
      <QuickAddForm today={today} onSaved={jest.fn()} />,
      routes({
        'POST /transactions': () => new Response('{}', { status: 201 }),
      }),
    );
    await screen.findByRole('radio', { name: 'Fun' });
    await type(['3']);
    await fireEvent.press(screen.getByRole('radio', { name: 'Food' }));
    await fireEvent.press(screen.getByRole('radio', { name: 'Bank' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Previous day' }));
    expect(screen.getByText('Yesterday')).toBeOnTheScreen();
    await fireEvent.changeText(screen.getByLabelText('Note'), ' coffee ');
    await fireEvent.press(screen.getByRole('button', { name: 'Save expense' }));
    await waitFor(() =>
      expect(api.calls.find((c) => c.method === 'POST')?.body).toMatchObject({
        sourceId: 's1',
        date: '2026-12-15',
        note: 'coffee',
      }),
    );
  });

  it('leaves the form straight away with an optimistic dashboard and a success haptic', async () => {
    const onSaved = jest.fn();
    let release: (value: Response) => void = () => {};
    const { queryClient } = await renderWithApi(
      <QuickAddForm today={today} onSaved={onSaved} />,
      routes({
        'POST /transactions': () =>
          new Promise<Response>((resolve) => {
            release = resolve;
          }),
      }),
    );
    queryClient.setQueryData(queryKeys.dashboard, dashboard());
    await screen.findByRole('radio', { name: 'Fun' });
    await type(['5']);
    await fireEvent.press(screen.getByRole('radio', { name: 'Fun' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Save expense' }));
    await waitFor(() => expect(onSaved).toHaveBeenCalledTimes(1));
    expect(
      queryClient.getQueryData<ReturnType<typeof dashboard>>(
        queryKeys.dashboard,
      )?.incomeBar.spent.amountCents,
    ).toBe(50500);
    expect(Haptics.notificationAsync).not.toHaveBeenCalled();
    release(new Response('{}', { status: 201 }));
    await waitFor(() =>
      expect(Haptics.notificationAsync).toHaveBeenCalledWith('success'),
    );
  });

  it('rolls the dashboard back and tells the user when saving fails', async () => {
    const alert = jest.spyOn(Alert, 'alert').mockImplementation(() => {});
    const { queryClient } = await renderWithApi(
      <QuickAddForm today={today} onSaved={jest.fn()} />,
      routes({
        'POST /transactions': () =>
          new Response(
            JSON.stringify({
              title: 'Conflict',
              detail: 'Source is archived',
              status: 409,
            }),
            {
              status: 409,
              headers: { 'Content-Type': 'application/problem+json' },
            },
          ),
      }),
    );
    queryClient.setQueryData(queryKeys.dashboard, dashboard());
    await screen.findByRole('radio', { name: 'Fun' });
    await type(['5']);
    await fireEvent.press(screen.getByRole('radio', { name: 'Fun' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Save expense' }));
    await waitFor(() =>
      expect(alert).toHaveBeenCalledWith(
        'Could not save the expense',
        'Source is archived',
      ),
    );
    expect(
      queryClient.getQueryData<ReturnType<typeof dashboard>>(
        queryKeys.dashboard,
      )?.incomeBar.spent.amountCents,
    ).toBe(50000);
    expect(Haptics.notificationAsync).toHaveBeenCalledWith('error');
    alert.mockRestore();
  });

  it('edits an existing expense with its values filled in, waiting for the server', async () => {
    const onSaved = jest.fn();
    const { api } = await renderWithApi(
      <QuickAddForm
        today={today}
        onSaved={onSaved}
        transaction={transaction('t9', {
          amount: { amountCents: 1250, currency: 'EUR' },
          categoryId: 'bills',
          sourceId: 's1',
          date: '2026-12-14',
          note: 'gas',
        })}
      />,
      routes({ 'PATCH /transactions/t9': () => transaction('t9') }),
    );
    await screen.findByRole('radio', { name: 'Fun' });
    expect(screen.getByLabelText('Amount')).toHaveTextContent('12,50 €');
    expect(screen.getByRole('radio', { name: 'Bills' })).toBeChecked();
    await type(['Delete digit', 'Delete digit', 'Delete digit']);
    await fireEvent.changeText(screen.getByLabelText('Note'), '');
    await fireEvent.press(screen.getByRole('button', { name: 'Save expense' }));
    await waitFor(() => expect(onSaved).toHaveBeenCalled());
    expect(api.calls.find((c) => c.method === 'PATCH')?.body).toEqual({
      amount: { amountCents: 1200, currency: 'EUR' },
      categoryId: 'bills',
      sourceId: 's1',
      date: '2026-12-14',
      note: null,
    });
  });

  it('saves once when Save is tapped twice quickly', async () => {
    const { api } = await renderWithApi(
      <QuickAddForm today={today} onSaved={jest.fn()} />,
      routes({
        'POST /transactions': () =>
          new Promise((resolve) =>
            setTimeout(() => resolve(new Response('{}', { status: 201 })), 50),
          ),
      }),
    );
    await screen.findByRole('radio', { name: 'Fun' });
    await type(['5']);
    await fireEvent.press(screen.getByRole('radio', { name: 'Fun' }));
    const save = screen.getByRole('button', { name: 'Save expense' });
    await Promise.all([fireEvent.press(save), fireEvent.press(save)]);
    await waitFor(() =>
      expect(api.calls.filter((c) => c.method === 'POST')).toHaveLength(1),
    );
    await new Promise((r) => setTimeout(r, 100));
    expect(api.calls.filter((c) => c.method === 'POST')).toHaveLength(1);
  });
});
