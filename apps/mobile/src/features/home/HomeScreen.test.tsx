import { formatMoney } from '@kakeibo/shared';
import { screen } from '@testing-library/react-native';
import { dashboard } from '@/test/fixtures';
import { renderWithApi } from '@/test/render';
import { HomeScreen } from './HomeScreen';

describe('HomeScreen', () => {
  it('shows safe-to-spend today and the month budget from the dashboard', async () => {
    await renderWithApi(<HomeScreen />, {
      'GET /dashboard': () => dashboard(),
    });
    expect(await screen.findByText(formatMoney(4250))).toBeOnTheScreen();
    expect(screen.getByText('Safe to spend today')).toBeOnTheScreen();
    expect(
      screen.getByText(`${formatMoney(50000)} of ${formatMoney(150000)}`),
    ).toBeOnTheScreen();
  });

  it('shows the income bar and net worth split into allocated and free money', async () => {
    await renderWithApi(<HomeScreen />, {
      'GET /dashboard': () =>
        dashboard({
          allocatedToGoals: { amountCents: 200000, currency: 'EUR' },
          freeMoney: { amountCents: 1034500, currency: 'EUR' },
        }),
    });
    expect(
      await screen.findByRole('progressbar', { name: /Income bar/ }),
    ).toBeOnTheScreen();
    expect(
      screen.getByText(`${formatMoney(200000)} in goals`),
    ).toBeOnTheScreen();
    expect(screen.getByText(`${formatMoney(1034500)} free`)).toBeOnTheScreen();
  });

  it('shows an error with a retry when the dashboard fails', async () => {
    await renderWithApi(<HomeScreen />, {
      'GET /dashboard': () =>
        new Response(JSON.stringify({ title: 'Boom' }), { status: 500 }),
    });
    expect(
      await screen.findByRole('button', { name: 'Retry' }),
    ).toBeOnTheScreen();
  });

  it('shows the demo banner when the server runs the demo', async () => {
    await renderWithApi(<HomeScreen />, {
      'GET /dashboard': () => dashboard(),
      'GET /config': () => ({ demoMode: true }),
    });
    expect(
      await screen.findByText('Demo — data resets daily at 00:05 Lisbon time'),
    ).toBeOnTheScreen();
  });
});
