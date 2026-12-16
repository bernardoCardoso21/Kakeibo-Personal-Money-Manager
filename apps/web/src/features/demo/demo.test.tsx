import { ApiError } from '@kakeibo/shared';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it, vi } from 'vitest';
import { API, server } from '@/test/server';
import { renderWithApi } from '@/test/utils';
import { DemoBanner } from './DemoBanner';
import { TryDemoButton } from './TryDemoButton';

const config = (demoMode: boolean) =>
  server.use(http.get(`${API}/config`, () => HttpResponse.json({ demoMode })));

describe('DemoBanner', () => {
  it('announces that the data resets daily when the server runs the demo', async () => {
    config(true);
    renderWithApi(<DemoBanner />);
    expect(
      await screen.findByText('Demo — data resets daily at 00:05 Lisbon time'),
    ).toBeInTheDocument();
  });

  it('shows nothing on a normal server', async () => {
    config(false);
    const { container } = renderWithApi(<DemoBanner />);
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(container).toBeEmptyDOMElement();
  });
});

describe('TryDemoButton', () => {
  it('starts the demo with one click', async () => {
    config(true);
    const onDemo = vi.fn().mockResolvedValue(undefined);
    renderWithApi(<TryDemoButton onDemo={onDemo} />);
    await userEvent.click(
      await screen.findByRole('button', { name: 'Try the demo' }),
    );
    await waitFor(() => expect(onDemo).toHaveBeenCalledTimes(1));
  });

  it('is hidden on a normal server', async () => {
    config(false);
    const { container } = renderWithApi(<TryDemoButton onDemo={vi.fn()} />);
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(container).toBeEmptyDOMElement();
  });

  it('shows why the demo could not start', async () => {
    config(true);
    const onDemo = vi
      .fn()
      .mockRejectedValue(
        new ApiError(429, { title: 'Too Many Requests', detail: 'Slow down' }),
      );
    renderWithApi(<TryDemoButton onDemo={onDemo} />);
    await userEvent.click(
      await screen.findByRole('button', { name: 'Try the demo' }),
    );
    expect(await screen.findByText('Slow down')).toBeInTheDocument();
  });
});
