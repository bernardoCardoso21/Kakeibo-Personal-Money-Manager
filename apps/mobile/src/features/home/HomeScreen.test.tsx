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

  it('shows an error with a retry when the dashboard fails', async () => {
    await renderWithApi(<HomeScreen />, {
      'GET /dashboard': () =>
        new Response(JSON.stringify({ title: 'Boom' }), { status: 500 }),
    });
    expect(
      await screen.findByRole('button', { name: 'Retry' }),
    ).toBeOnTheScreen();
  });
});
