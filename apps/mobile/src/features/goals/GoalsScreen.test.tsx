import { formatMoney } from '@kakeibo/shared';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { eur, goal } from '@/test/fixtures';
import { renderWithApi } from '@/test/render';
import { GoalsScreen } from './GoalsScreen';

const today = '2026-12-16';

const routes = () => ({
  'GET /goals': () => ({
    items: [
      goal('g1', 'Japan move'),
      goal('g2', 'Laptop', {
        deadline: '2027-06-30',
        requiredPerMonth: eur(12500),
      }),
    ],
  }),
  'POST /goals': () => goal('g3', 'Bike'),
  'POST /goals/g1/contributions': () => ({}),
  'PATCH /goals/g1': () => goal('g1', 'Japan'),
  'DELETE /goals/g2': () => new Response(null, { status: 204 }),
});

const call = (
  api: { calls: Array<{ method: string; path: string; body: unknown }> },
  method: string,
  path: string,
) => api.calls.find((c) => c.method === method && c.path === path);

describe('GoalsScreen', () => {
  it('shows each goal with its progress and the required monthly saving', async () => {
    await renderWithApi(<GoalsScreen today={today} />, routes());
    expect(await screen.findByText('Japan move')).toBeOnTheScreen();
    expect(
      screen.getAllByText(`${formatMoney(25000)} of ${formatMoney(100000)}`),
    ).toHaveLength(2);
    expect(screen.getAllByText('25%')).toHaveLength(2);
    expect(
      screen.getByText(`${formatMoney(12500)} per month to reach it`),
    ).toBeOnTheScreen();
    expect(
      screen.getByRole('progressbar', { name: 'Japan move progress' }),
    ).toHaveProp('accessibilityValue', { min: 0, max: 100, now: 25 });
  });

  it('creates a goal', async () => {
    const { api } = await renderWithApi(
      <GoalsScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Add goal' }),
    );
    await fireEvent.changeText(screen.getByLabelText('Name'), 'Bike');
    await fireEvent.changeText(screen.getByLabelText('Target'), '800');
    await fireEvent.press(screen.getByRole('button', { name: 'Save goal' }));
    await waitFor(() =>
      expect(call(api, 'POST', '/goals')?.body).toMatchObject({
        name: 'Bike',
        target: { amountCents: 80000, currency: 'EUR' },
      }),
    );
  });

  it('validates a goal before saving', async () => {
    const { api } = await renderWithApi(
      <GoalsScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Add goal' }),
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Save goal' }));
    expect(await screen.findByText('Required')).toBeOnTheScreen();
    expect(call(api, 'POST', '/goals')).toBeUndefined();
  });

  it('contributes to a goal', async () => {
    const { api } = await renderWithApi(
      <GoalsScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Contribute to Japan move' }),
    );
    await fireEvent.changeText(screen.getByLabelText('Amount'), '50');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save contribution' }),
    );
    await waitFor(() =>
      expect(call(api, 'POST', '/goals/g1/contributions')?.body).toMatchObject({
        amount: { amountCents: 5000, currency: 'EUR' },
        date: today,
      }),
    );
  });

  it('withdraws from a goal with a negative amount', async () => {
    const { api } = await renderWithApi(
      <GoalsScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Contribute to Japan move' }),
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Withdraw' }));
    await fireEvent.changeText(screen.getByLabelText('Amount'), '20');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save contribution' }),
    );
    await waitFor(() =>
      expect(call(api, 'POST', '/goals/g1/contributions')?.body).toMatchObject({
        amount: { amountCents: -2000, currency: 'EUR' },
      }),
    );
  });

  it('deletes a goal', async () => {
    const { api } = await renderWithApi(
      <GoalsScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Delete Laptop' }),
    );
    await waitFor(() => expect(call(api, 'DELETE', '/goals/g2')).toBeDefined());
  });

  it('shows an empty state', async () => {
    await renderWithApi(<GoalsScreen today={today} />, {
      'GET /goals': () => ({ items: [] }),
    });
    expect(await screen.findByText('No goals yet')).toBeOnTheScreen();
  });

  it('edits a goal', async () => {
    const { api } = await renderWithApi(
      <GoalsScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Edit Japan move' }),
    );
    await fireEvent.changeText(
      await screen.findByDisplayValue('Japan move'),
      'Japan',
    );
    await fireEvent.changeText(screen.getByLabelText('Target'), '1500');
    await fireEvent.press(screen.getByRole('button', { name: 'Save goal' }));
    await waitFor(() =>
      expect(call(api, 'PATCH', '/goals/g1')?.body).toMatchObject({
        name: 'Japan',
        target: { amountCents: 150000, currency: 'EUR' },
      }),
    );
  });

  it('archives a goal', async () => {
    const { api } = await renderWithApi(
      <GoalsScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Archive Japan move' }),
    );
    await waitFor(() =>
      expect(call(api, 'PATCH', '/goals/g1')?.body).toEqual({ archived: true }),
    );
  });

  it('records a note with a contribution', async () => {
    const { api } = await renderWithApi(
      <GoalsScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Contribute to Japan move' }),
    );
    await fireEvent.changeText(screen.getByLabelText('Amount'), '10');
    await fireEvent.changeText(screen.getByLabelText('Note'), 'Bonus');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save contribution' }),
    );
    await waitFor(() =>
      expect(call(api, 'POST', '/goals/g1/contributions')?.body).toMatchObject({
        note: 'Bonus',
      }),
    );
  });
});
