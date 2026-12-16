import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { category } from '@/test/fixtures';
import { renderWithApi } from '@/test/render';
import { CategoriesScreen } from './CategoriesScreen';

const routes = (extra = {}) => ({
  'GET /categories': () => ({
    items: [
      category('food', 'Food', 1, { isSystem: true }),
      category('gym', 'Gym', 2),
      category('salary', 'Salary', 1, { kind: 'income', isSystem: true }),
    ],
  }),
  'POST /categories': () => category('new', 'Volleyball', 3),
  'PATCH /categories/gym': () => category('gym', 'Gym 2', 2),
  'POST /categories/gym/archive': () => category('gym', 'Gym', 2),
  ...extra,
});

type Api = { calls: Array<{ method: string; path: string; body: unknown }> };
const call = (api: Api, method: string, path: string) =>
  api.calls.find((c) => c.method === method && c.path === path);

describe('CategoriesScreen', () => {
  it('lists expense and income categories separately', async () => {
    await renderWithApi(<CategoriesScreen />, routes());
    expect(await screen.findByText('Expense categories')).toBeOnTheScreen();
    expect(screen.getByText('Income categories')).toBeOnTheScreen();
    expect(screen.getByText('Food')).toBeOnTheScreen();
    expect(screen.getByText('Gym')).toBeOnTheScreen();
    expect(screen.getByText('Salary')).toBeOnTheScreen();
  });

  it('creates a category with a colour', async () => {
    const { api } = await renderWithApi(<CategoriesScreen />, routes());
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Add category' }),
    );
    await fireEvent.changeText(screen.getByLabelText('Name'), 'Volleyball');
    await fireEvent.press(screen.getByRole('button', { name: 'Blue' }));
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save category' }),
    );
    await waitFor(() =>
      expect(call(api, 'POST', '/categories')?.body).toMatchObject({
        name: 'Volleyball',
        kind: 'expense',
        color: '#2563eb',
      }),
    );
  });

  it('creates an income category', async () => {
    const { api } = await renderWithApi(<CategoriesScreen />, routes());
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Add category' }),
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Income' }));
    await fireEvent.changeText(screen.getByLabelText('Name'), 'Gifts');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save category' }),
    );
    await waitFor(() =>
      expect(call(api, 'POST', '/categories')?.body).toMatchObject({
        name: 'Gifts',
        kind: 'income',
      }),
    );
  });

  it('requires a name', async () => {
    const { api } = await renderWithApi(<CategoriesScreen />, routes());
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Add category' }),
    );
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save category' }),
    );
    expect(await screen.findByText('Required')).toBeOnTheScreen();
    expect(call(api, 'POST', '/categories')).toBeUndefined();
  });

  it('renames a category', async () => {
    const { api } = await renderWithApi(<CategoriesScreen />, routes());
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Edit Gym' }),
    );
    await fireEvent.changeText(await screen.findByDisplayValue('Gym'), 'Gym 2');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save category' }),
    );
    await waitFor(() =>
      expect(call(api, 'PATCH', '/categories/gym')?.body).toMatchObject({
        name: 'Gym 2',
      }),
    );
  });

  it('archives a custom category but not a system one', async () => {
    const { api } = await renderWithApi(<CategoriesScreen />, routes());
    expect(screen.queryByRole('button', { name: 'Archive Food' })).toBeNull();
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Archive Gym' }),
    );
    await waitFor(() =>
      expect(call(api, 'POST', '/categories/gym/archive')).toBeDefined(),
    );
    expect(screen.queryByRole('button', { name: 'Archive Food' })).toBeNull();
  });
});
