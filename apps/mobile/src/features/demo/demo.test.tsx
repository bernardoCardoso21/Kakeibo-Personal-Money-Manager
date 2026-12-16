import { ApiError } from '@kakeibo/shared';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { renderWithApi } from '@/test/render';
import { DemoBanner } from './DemoBanner';
import { TryDemoButton } from './TryDemoButton';

const config = (demoMode: boolean) => ({ 'GET /config': () => ({ demoMode }) });

describe('DemoBanner', () => {
  it('announces the daily reset when the server runs the demo', async () => {
    await renderWithApi(<DemoBanner />, config(true));
    expect(
      await screen.findByText('Demo — data resets daily at 00:05 Lisbon time'),
    ).toBeOnTheScreen();
  });

  it('shows nothing on a normal server', async () => {
    const { api } = await renderWithApi(<DemoBanner />, config(false));
    await waitFor(() =>
      expect(api.calls.some((c) => c.path === '/config')).toBe(true),
    );
    expect(screen.queryByText(/Demo/)).toBeNull();
  });
});

describe('TryDemoButton', () => {
  it('starts the demo with one press', async () => {
    const onDemo = jest.fn().mockResolvedValue(undefined);
    await renderWithApi(<TryDemoButton onDemo={onDemo} />, config(true));
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Try the demo' }),
    );
    expect(onDemo).toHaveBeenCalledTimes(1);
  });

  it('is hidden on a normal server', async () => {
    const { api } = await renderWithApi(
      <TryDemoButton onDemo={jest.fn()} />,
      config(false),
    );
    await waitFor(() =>
      expect(api.calls.some((c) => c.path === '/config')).toBe(true),
    );
    expect(screen.queryByRole('button', { name: 'Try the demo' })).toBeNull();
  });

  it('shows why the demo could not start', async () => {
    const onDemo = jest
      .fn()
      .mockRejectedValue(
        new ApiError(429, { title: 'Too Many Requests', detail: 'Slow down' }),
      );
    await renderWithApi(<TryDemoButton onDemo={onDemo} />, config(true));
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Try the demo' }),
    );
    expect(await screen.findByRole('alert')).toHaveTextContent('Slow down');
  });
});
