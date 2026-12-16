import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { eur, source, transaction } from '@/test/fixtures';
import { renderWithApi } from '@/test/render';
import { TransferEditForm } from './TransferEditForm';

const existing = transaction('t7', {
  type: 'transfer',
  amount: eur(10000),
  sourceId: 's2',
  toSourceId: 's1',
  categoryId: undefined,
});

const routes = () => ({
  'GET /sources': () => ({
    items: [source('s1', 'Bank 1'), source('s2', 'Cardmarket')],
  }),
  'PATCH /transactions/t7': () => existing,
});

describe('TransferEditForm', () => {
  it('changes the amount and swaps direction', async () => {
    const onSaved = jest.fn();
    const { api } = await renderWithApi(
      <TransferEditForm
        today="2026-12-16"
        transaction={existing}
        onSaved={onSaved}
      />,
      routes(),
    );
    await fireEvent.changeText(
      await screen.findByDisplayValue('100,00'),
      '120',
    );
    await fireEvent.press(screen.getByRole('button', { name: 'From Bank 1' }));
    await fireEvent.press(
      screen.getByRole('button', { name: 'To Cardmarket' }),
    );
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save transfer' }),
    );
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.method === 'PATCH' && c.path === '/transactions/t7',
        )?.body,
      ).toMatchObject({
        amount: { amountCents: 12000, currency: 'EUR' },
        sourceId: 's1',
        toSourceId: 's2',
      }),
    );
    await waitFor(() => expect(onSaved).toHaveBeenCalled());
  });

  it('refuses the same source on both sides', async () => {
    const { api } = await renderWithApi(
      <TransferEditForm
        today="2026-12-16"
        transaction={existing}
        onSaved={jest.fn()}
      />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'To Cardmarket' }),
    );
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save transfer' }),
    );
    expect(
      await screen.findByText('Choose a different source'),
    ).toBeOnTheScreen();
    expect(api.calls.some((c) => c.method === 'PATCH')).toBe(false);
  });
});
