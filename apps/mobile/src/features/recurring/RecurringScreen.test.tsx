import { formatMoney } from '@kakeibo/shared';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { category, eur, recurringRule, source } from '@/test/fixtures';
import { renderWithApi } from '@/test/render';
import { RecurringScreen } from './RecurringScreen';

const today = '2026-12-16';

const routes = (extra = {}) => ({
  'GET /recurring': () => ({
    items: [
      recurringRule('r1'),
      recurringRule('r2', {
        type: 'income',
        incomeKind: 'regular',
        amount: eur(200000),
        categoryId: 'salary',
        note: 'Salary',
        paused: true,
        dayOfMonth: 25,
      }),
    ],
  }),
  'GET /sources': () => ({ items: [source('s1', 'Bank 1')] }),
  'GET /categories': ({ url }: Request) =>
    new URL(url).searchParams.get('kind') === 'income'
      ? { items: [category('salary', 'Salary', 1, { kind: 'income' })] }
      : { items: [category('subs', 'Subscriptions', 1)] },
  'POST /recurring': () => ({}),
  'PATCH /recurring/r1': () => ({}),
  'POST /recurring/r1/pause': () => ({}),
  'POST /recurring/r2/resume': () => ({}),
  'DELETE /recurring/r1': () => new Response(null, { status: 204 }),
  ...extra,
});

type Api = { calls: Array<{ method: string; path: string; body: unknown }> };
const call = (api: Api, method: string, path: string) =>
  api.calls.find((c) => c.method === method && c.path === path);

describe('RecurringScreen', () => {
  it('lists rules with amount, schedule, next run and paused state', async () => {
    await renderWithApi(<RecurringScreen today={today} />, routes());
    expect(await screen.findByText('Netflix')).toBeOnTheScreen();
    expect(screen.getByText(`-${formatMoney(1299)}`)).toBeOnTheScreen();
    expect(screen.getByText('Every month on day 5')).toBeOnTheScreen();
    expect(screen.getAllByText('Next: 2027-01-05')).toHaveLength(2);
    expect(screen.getByText('Salary')).toBeOnTheScreen();
    expect(screen.getByText(`+${formatMoney(200000)}`)).toBeOnTheScreen();
    expect(screen.getByText('Paused')).toBeOnTheScreen();
  });

  it('pauses an active rule and resumes a paused one', async () => {
    const { api } = await renderWithApi(
      <RecurringScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Pause Netflix' }),
    );
    await waitFor(() =>
      expect(call(api, 'POST', '/recurring/r1/pause')).toBeDefined(),
    );
    await fireEvent.press(
      screen.getByRole('button', { name: 'Resume Salary' }),
    );
    await waitFor(() =>
      expect(call(api, 'POST', '/recurring/r2/resume')).toBeDefined(),
    );
  });

  it('deletes a rule', async () => {
    const { api } = await renderWithApi(
      <RecurringScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Delete Netflix' }),
    );
    await waitFor(() =>
      expect(call(api, 'DELETE', '/recurring/r1')).toBeDefined(),
    );
  });

  it('adds a monthly expense rule', async () => {
    const { api } = await renderWithApi(
      <RecurringScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Add recurring' }),
    );
    await fireEvent.changeText(await screen.findByLabelText('Amount'), '9,99');
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Source Bank 1' }),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Category Subscriptions' }),
    );
    await fireEvent.changeText(screen.getByLabelText('Day of month'), '12');
    await fireEvent.changeText(screen.getByLabelText('Note'), 'Spotify');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save recurring' }),
    );
    await waitFor(() =>
      expect(call(api, 'POST', '/recurring')?.body).toMatchObject({
        type: 'expense',
        amount: { amountCents: 999, currency: 'EUR' },
        sourceId: 's1',
        categoryId: 'subs',
        frequency: 'monthly',
        interval: 1,
        dayOfMonth: 12,
        startDate: today,
        note: 'Spotify',
      }),
    );
  });

  it('adds an income rule that needs regular or extra', async () => {
    const { api } = await renderWithApi(
      <RecurringScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Add recurring' }),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Income' }),
    );
    await fireEvent.changeText(await screen.findByLabelText('Amount'), '2000');
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Source Bank 1' }),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Category Salary' }),
    );
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save recurring' }),
    );
    expect(
      await screen.findByText('Choose regular or extra'),
    ).toBeOnTheScreen();
    expect(call(api, 'POST', '/recurring')).toBeUndefined();
    await fireEvent.press(screen.getByRole('button', { name: 'Regular' }));
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save recurring' }),
    );
    await waitFor(() =>
      expect(call(api, 'POST', '/recurring')?.body).toMatchObject({
        type: 'income',
        incomeKind: 'regular',
        categoryId: 'salary',
      }),
    );
  });

  it('edits the amount of an existing rule', async () => {
    const { api } = await renderWithApi(
      <RecurringScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Edit Netflix' }),
    );
    const amount = await screen.findByDisplayValue('12,99');
    await fireEvent.changeText(amount, '13,99');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save recurring' }),
    );
    await waitFor(() =>
      expect(call(api, 'PATCH', '/recurring/r1')?.body).toMatchObject({
        amount: { amountCents: 1399, currency: 'EUR' },
        sourceId: 's1',
        categoryId: 'subs',
      }),
    );
  });

  it('shows an empty state', async () => {
    await renderWithApi(<RecurringScreen today={today} />, {
      ...routes(),
      'GET /recurring': () => ({ items: [] }),
    });
    expect(
      await screen.findByText('No recurring transactions yet'),
    ).toBeOnTheScreen();
  });
});
