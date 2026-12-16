import { formatMoney } from '@kakeibo/shared';
import { fireEvent, screen } from '@testing-library/react-native';
import { summary } from '@/test/fixtures';
import { renderWithApi } from '@/test/render';
import { ReportsScreen } from './ReportsScreen';

const today = '2026-12-16';

const routes = () => ({
  'GET /summary/month/2026-12': () => summary('month', '2026-12'),
  'GET /summary/month/2026-11': () =>
    summary('month', '2026-11', {
      spent: { amountCents: 70000, currency: 'EUR' },
    }),
  'GET /summary/week/2026-W51': () => summary('week', '2026-W51'),
  'GET /summary/week/2026-W50': () => summary('week', '2026-W50'),
  'GET /summary/day/2026-12-16': () => summary('day', '2026-12-16'),
  'GET /summary/day/2026-12-15': () => summary('day', '2026-12-15'),
});

describe('ReportsScreen', () => {
  it('starts on the current month with totals and the category breakdown', async () => {
    await renderWithApi(<ReportsScreen today={today} />, routes());
    expect(await screen.findByText('December 2026')).toBeOnTheScreen();
    expect(screen.getByText(formatMoney(200000))).toBeOnTheScreen();
    expect(screen.getByText('Food')).toBeOnTheScreen();
    expect(screen.getByText(formatMoney(30000))).toBeOnTheScreen();
    expect(screen.getByText('60%')).toBeOnTheScreen();
    expect(screen.getByText('TCGs')).toBeOnTheScreen();
  });

  it('moves to the previous period with the Previous button', async () => {
    await renderWithApi(<ReportsScreen today={today} />, routes());
    await screen.findByText('December 2026');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Previous period' }),
    );
    expect(await screen.findByText('November 2026')).toBeOnTheScreen();
    expect(
      await screen.findByText(
        `${formatMoney(70000)} of ${formatMoney(150000)}`,
      ),
    ).toBeOnTheScreen();
  });

  it('does not go past the current period', async () => {
    await renderWithApi(<ReportsScreen today={today} />, routes());
    await screen.findByText('December 2026');
    expect(screen.getByRole('button', { name: 'Next period' })).toBeDisabled();
  });

  it('switches between day, week and month and resets to the current period', async () => {
    await renderWithApi(<ReportsScreen today={today} />, routes());
    await screen.findByText('December 2026');
    await fireEvent.press(screen.getByRole('tab', { name: 'Week' }));
    expect(await screen.findByText(/Week 51/)).toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('tab', { name: 'Day' }));
    expect(
      await screen.findByText(/Wednesday, 16 December 2026/),
    ).toBeOnTheScreen();
  });

  it('shows an empty state when there are no expenses', async () => {
    await renderWithApi(<ReportsScreen today={today} />, {
      ...routes(),
      'GET /summary/month/2026-12': () =>
        summary('month', '2026-12', { byCategory: [] }),
    });
    expect(
      await screen.findByText('No expenses in this period'),
    ).toBeOnTheScreen();
  });
});
