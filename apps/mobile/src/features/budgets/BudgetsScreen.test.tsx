import { formatMoney } from '@kakeibo/shared';
import { screen } from '@testing-library/react-native';
import { dashboard } from '@/test/fixtures';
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
});
