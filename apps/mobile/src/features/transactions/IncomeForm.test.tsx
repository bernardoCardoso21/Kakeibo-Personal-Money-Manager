import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { category, eur, source, transaction } from '@/test/fixtures';
import { renderWithApi } from '@/test/render';
import { IncomeForm } from './IncomeForm';

const today = '2026-12-16';

const routes = (extra = {}) => ({
  'GET /categories': () => ({
    items: [category('salary', 'Salary', 1, { kind: 'income' })],
  }),
  'GET /sources': () => ({ items: [source('s1', 'Bank 1')] }),
  'POST /transactions': () => transaction('new', { type: 'income' }),
  'PATCH /transactions/t9': () => transaction('t9', { type: 'income' }),
  ...extra,
});

type Api = { calls: Array<{ method: string; path: string; body: unknown }> };
const call = (api: Api, method: string, path: string) =>
  api.calls.find((c) => c.method === method && c.path === path);

describe('IncomeForm', () => {
  it('records an extra income that adds to the budget by default', async () => {
    const onSaved = jest.fn();
    const { api } = await renderWithApi(
      <IncomeForm today={today} onSaved={onSaved} />,
      routes(),
    );
    await fireEvent.changeText(await screen.findByLabelText('Amount'), '50');
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Source Bank 1' }),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Category Salary' }),
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Extra' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Save income' }));
    await waitFor(() =>
      expect(call(api, 'POST', '/transactions')?.body).toMatchObject({
        type: 'income',
        amount: { amountCents: 5000, currency: 'EUR' },
        sourceId: 's1',
        categoryId: 'salary',
        incomeKind: 'extra',
        addsToBudget: true,
        date: today,
      }),
    );
    await waitFor(() => expect(onSaved).toHaveBeenCalled());
  });

  it('lets an extra income stay out of the budget', async () => {
    const { api } = await renderWithApi(
      <IncomeForm today={today} onSaved={jest.fn()} />,
      routes(),
    );
    await fireEvent.changeText(await screen.findByLabelText('Amount'), '50');
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Source Bank 1' }),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Category Salary' }),
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Extra' }));
    await fireEvent.press(
      screen.getByRole('button', { name: "Don't add to budget" }),
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Save income' }));
    await waitFor(() =>
      expect(call(api, 'POST', '/transactions')?.body).toMatchObject({
        addsToBudget: false,
      }),
    );
  });

  it('asks for regular or extra', async () => {
    const { api } = await renderWithApi(
      <IncomeForm today={today} onSaved={jest.fn()} />,
      routes(),
    );
    await fireEvent.changeText(await screen.findByLabelText('Amount'), '50');
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Source Bank 1' }),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Category Salary' }),
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Save income' }));
    expect(
      await screen.findByText('Choose regular or extra'),
    ).toBeOnTheScreen();
    expect(call(api, 'POST', '/transactions')).toBeUndefined();
  });

  it('edits an existing income', async () => {
    const existing = transaction('t9', {
      type: 'income',
      amount: eur(20000),
      categoryId: 'salary',
      incomeKind: 'regular',
      addsToBudget: false,
      note: 'March',
    });
    const { api } = await renderWithApi(
      <IncomeForm today={today} transaction={existing} onSaved={jest.fn()} />,
      routes(),
    );
    const amount = await screen.findByDisplayValue('200,00');
    await fireEvent.changeText(amount, '210');
    await fireEvent.press(screen.getByRole('button', { name: 'Save income' }));
    await waitFor(() =>
      expect(call(api, 'PATCH', '/transactions/t9')?.body).toMatchObject({
        amount: { amountCents: 21000, currency: 'EUR' },
        note: 'March',
        incomeKind: 'regular',
      }),
    );
  });
});
