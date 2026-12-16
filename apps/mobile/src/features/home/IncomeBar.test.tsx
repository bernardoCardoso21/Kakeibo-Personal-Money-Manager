import { formatMoney } from '@kakeibo/shared';
import { render, screen } from '@testing-library/react-native';
import { dashboard, eur } from '@/test/fixtures';
import { IncomeBar } from './IncomeBar';

const bar = (
  over: Partial<ReturnType<typeof dashboard>['incomeBar']> = {},
) => ({
  ...dashboard().incomeBar,
  ...over,
});

describe('IncomeBar', () => {
  it('shows spent of capacity income and what is left', async () => {
    await render(<IncomeBar bar={bar()} />);
    expect(screen.getByText(formatMoney(50000))).toBeOnTheScreen();
    expect(
      screen.getByText(`of ${formatMoney(200000)} income`),
    ).toBeOnTheScreen();
    expect(screen.getByText(`${formatMoney(150000)} left`)).toBeOnTheScreen();
  });

  it('exposes the bar as a progressbar with the percentage', async () => {
    await render(<IncomeBar bar={bar({ percent: 25 })} />);
    const progress = screen.getByRole('progressbar', { name: /Income bar/ });
    expect(progress).toHaveProp('accessibilityValue', {
      min: 0,
      max: 100,
      now: 25,
    });
  });

  it('describes received, expected and status in the accessible label', async () => {
    await render(
      <IncomeBar
        bar={bar({
          expected: eur(100000),
          capacity: eur(300000),
          remaining: eur(250000),
          status: 'warning',
        })}
      />,
    );
    const label = screen.getByRole('progressbar').props.accessibilityLabel;
    expect(label).toContain(`Received ${formatMoney(200000)}`);
    expect(label).toContain(`expected ${formatMoney(100000)}`);
    expect(label).toContain('Close to the limit');
  });

  it('says how much it is over when spending passes the income', async () => {
    await render(
      <IncomeBar
        bar={bar({
          spent: eur(250000),
          remaining: eur(-50000),
          percent: 125,
          status: 'over',
        })}
      />,
    );
    expect(screen.getByText(`${formatMoney(50000)} over`)).toBeOnTheScreen();
    expect(screen.getByText('Over budget')).toBeOnTheScreen();
  });

  it('shows the expected income only when there is some', async () => {
    const { rerender } = await render(<IncomeBar bar={bar()} />);
    expect(screen.queryByText('Expected')).not.toBeOnTheScreen();
    await rerender(<IncomeBar bar={bar({ expected: eur(100000) })} />);
    expect(screen.getByText('Expected')).toBeOnTheScreen();
  });
});
