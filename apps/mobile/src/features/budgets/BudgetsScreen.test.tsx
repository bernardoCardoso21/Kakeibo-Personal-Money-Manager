import { formatMoney } from '@kakeibo/shared';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { dashboard, eur } from '@/test/fixtures';
import { renderWithApi } from '@/test/render';
import { BudgetsScreen } from './BudgetsScreen';

describe('BudgetsScreen', () => {
  it('shows the month budget, spent, remaining and status', async () => {
    await renderWithApi(<BudgetsScreen />, {
      'GET /dashboard': () =>
        dashboard({
          monthBudget: {
            effective: { amountCents: 100000, currency: 'EUR' },
            spent: { amountCents: 85000, currency: 'EUR' },
            remaining: { amountCents: 15000, currency: 'EUR' },
            percent: 85,
            status: 'warning',
          },
        }),
    });
    expect(await screen.findByText(formatMoney(100000))).toBeOnTheScreen();
    expect(screen.getByText(formatMoney(85000))).toBeOnTheScreen();
    expect(screen.getByText(formatMoney(15000))).toBeOnTheScreen();
    expect(screen.getByText('85% used · Close to the limit')).toBeOnTheScreen();
  });

  const budgetRoutes = (extra = {}) => ({
    'GET /dashboard': () => dashboard(),
    'GET /budgets/2026-12': () => ({
      month: '2026-12',
      base: eur(124000),
      baseSource: 'inherited',
      inheritedFrom: '2026-11',
      extra: eur(31000),
      effective: eur(155000),
    }),
    'PUT /budgets/2026-12': () => ({}),
    ...extra,
  });

  it('shows how the effective budget is built and the derived day and week', async () => {
    await renderWithApi(<BudgetsScreen />, budgetRoutes());
    expect(await screen.findByText('Base budget')).toBeOnTheScreen();
    expect(screen.getByText(formatMoney(124000))).toBeOnTheScreen();
    expect(screen.getByText('Inherited from November 2026')).toBeOnTheScreen();
    expect(screen.getByText('Extra income')).toBeOnTheScreen();
    expect(screen.getByText(formatMoney(31000))).toBeOnTheScreen();
    expect(
      screen.getByText(`About ${formatMoney(5000)} per day`),
    ).toBeOnTheScreen();
    expect(
      screen.getByText(`About ${formatMoney(35000)} per week`),
    ).toBeOnTheScreen();
  });

  it('sets the month budget', async () => {
    const { api } = await renderWithApi(<BudgetsScreen />, budgetRoutes());
    await fireEvent.changeText(
      await screen.findByLabelText('Monthly budget'),
      '1300',
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Save budget' }));
    await waitFor(() =>
      expect(
        api.calls.find(
          (c) => c.method === 'PUT' && c.path === '/budgets/2026-12',
        )?.body,
      ).toEqual({ amount: { amountCents: 130000, currency: 'EUR' } }),
    );
  });

  it('rejects an invalid budget amount', async () => {
    const { api } = await renderWithApi(<BudgetsScreen />, budgetRoutes());
    await fireEvent.changeText(
      await screen.findByLabelText('Monthly budget'),
      'abc',
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Save budget' }));
    expect(
      await screen.findByText('Enter a valid amount, like 12,50'),
    ).toBeOnTheScreen();
    expect(api.calls.some((c) => c.method === 'PUT')).toBe(false);
  });
});
