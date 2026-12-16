import { formatMoney } from '@kakeibo/shared';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { eur, source } from '@/test/fixtures';
import { renderWithApi } from '@/test/render';
import { SourcesScreen } from './SourcesScreen';

const today = '2026-12-16';

const routes = () => ({
  'GET /sources': () => ({
    items: [
      source('s1', 'Bank 1', { balance: eur(95000) }),
      source('s2', 'Cardmarket', { balance: eur(12000), kind: 'marketplace' }),
    ],
  }),
  'POST /sources': () => source('s3', 'Cash'),
  'POST /transfers': () => ({}),
  'POST /sources/s1/adjust': () => ({}),
  'POST /sources/s2/archive': () => source('s2', 'Cardmarket'),
  'PATCH /sources/s1': () => source('s1', 'Bank 1'),
  'POST /sources/s9/unarchive': () => source('s9', 'Old'),
});

const postBody = (
  api: { calls: Array<{ method: string; path: string; body: unknown }> },
  path: string,
) => api.calls.find((c) => c.method === 'POST' && c.path === path)?.body;

describe('SourcesScreen', () => {
  it('lists sources with their balances and the total', async () => {
    await renderWithApi(<SourcesScreen today={today} />, routes());
    expect(await screen.findByText('Bank 1')).toBeOnTheScreen();
    expect(screen.getByText(formatMoney(95000))).toBeOnTheScreen();
    expect(screen.getByText('Cardmarket')).toBeOnTheScreen();
    expect(screen.getByText(formatMoney(12000))).toBeOnTheScreen();
  });

  it('creates a source with an opening balance', async () => {
    const { api } = await renderWithApi(
      <SourcesScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Add source' }),
    );
    await fireEvent.changeText(screen.getByLabelText('Name'), 'Cash');
    await fireEvent.changeText(
      screen.getByLabelText('Opening balance'),
      '50,00',
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Cash kind' }));
    await fireEvent.press(screen.getByRole('button', { name: 'Save source' }));
    await waitFor(() =>
      expect(postBody(api, '/sources')).toMatchObject({
        name: 'Cash',
        kind: 'cash',
        openingBalance: { amountCents: 5000, currency: 'EUR' },
      }),
    );
  });

  it('shows validation errors without calling the API', async () => {
    const { api } = await renderWithApi(
      <SourcesScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Add source' }),
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Save source' }));
    expect(await screen.findByText('Required')).toBeOnTheScreen();
    expect(postBody(api, '/sources')).toBeUndefined();
  });

  it('transfers money between two sources', async () => {
    const { api } = await renderWithApi(
      <SourcesScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Transfer' }),
    );
    await fireEvent.press(
      screen.getByRole('button', { name: 'From Cardmarket' }),
    );
    await fireEvent.press(screen.getByRole('button', { name: 'To Bank 1' }));
    await fireEvent.changeText(screen.getByLabelText('Amount'), '100');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save transfer' }),
    );
    await waitFor(() =>
      expect(postBody(api, '/transfers')).toMatchObject({
        fromSourceId: 's2',
        toSourceId: 's1',
        amount: { amountCents: 10000, currency: 'EUR' },
        date: today,
      }),
    );
  });

  it('rejects a transfer to the same source', async () => {
    const { api } = await renderWithApi(
      <SourcesScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Transfer' }),
    );
    await fireEvent.press(screen.getByRole('button', { name: 'From Bank 1' }));
    await fireEvent.press(screen.getByRole('button', { name: 'To Bank 1' }));
    await fireEvent.changeText(screen.getByLabelText('Amount'), '10');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save transfer' }),
    );
    expect(
      await screen.findByText('Choose a different source'),
    ).toBeOnTheScreen();
    expect(postBody(api, '/transfers')).toBeUndefined();
  });

  it('reconciles a source to the real balance', async () => {
    const { api } = await renderWithApi(
      <SourcesScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Reconcile Bank 1' }),
    );
    await fireEvent.changeText(screen.getByLabelText('Actual balance'), '950');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save reconcile' }),
    );
    await waitFor(() =>
      expect(postBody(api, '/sources/s1/adjust')).toMatchObject({
        actualBalance: { amountCents: 95000, currency: 'EUR' },
      }),
    );
  });

  it('archives a source', async () => {
    const { api } = await renderWithApi(
      <SourcesScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Archive Cardmarket' }),
    );
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === 'POST' && c.path === '/sources/s2/archive',
        ),
      ).toBe(true),
    );
  });

  it('shows the API error when a save is rejected', async () => {
    await renderWithApi(<SourcesScreen today={today} />, {
      ...routes(),
      'POST /sources': () =>
        new Response(
          JSON.stringify({ title: 'Conflict', detail: 'Name taken' }),
          {
            status: 409,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
    });
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Add source' }),
    );
    await fireEvent.changeText(screen.getByLabelText('Name'), 'Cash');
    await fireEvent.press(screen.getByRole('button', { name: 'Save source' }));
    expect(await screen.findByText('Name taken')).toBeOnTheScreen();
  });

  it('edits the name and opening balance of a source', async () => {
    const { api } = await renderWithApi(
      <SourcesScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Edit Bank 1' }),
    );
    await fireEvent.changeText(
      await screen.findByDisplayValue('Bank 1'),
      'Main bank',
    );
    await fireEvent.changeText(
      screen.getByLabelText('Opening balance'),
      '1000',
    );
    await fireEvent.press(screen.getByRole('button', { name: 'Save source' }));
    await waitFor(() =>
      expect(
        api.calls.find((c) => c.method === 'PATCH' && c.path === '/sources/s1')
          ?.body,
      ).toMatchObject({
        name: 'Main bank',
        openingBalance: { amountCents: 100000, currency: 'EUR' },
      }),
    );
  });

  it('shows archived sources on request and restores one', async () => {
    const { api } = await renderWithApi(<SourcesScreen today={today} />, {
      ...routes(),
      'GET /sources': (request: Request) =>
        new URL(request.url).searchParams.get('includeArchived') === 'true'
          ? {
              items: [
                source('s1', 'Bank 1'),
                source('s9', 'Old', { archivedAt: '2026-11-01T00:00:00Z' }),
              ],
            }
          : { items: [source('s1', 'Bank 1')] },
    });
    expect(await screen.findByText('Bank 1')).toBeOnTheScreen();
    expect(screen.queryByText('Old')).toBeNull();
    await fireEvent.press(
      screen.getByRole('button', { name: 'Show archived' }),
    );
    expect(await screen.findByText('Old')).toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('button', { name: 'Restore Old' }));
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.method === 'POST' && c.path === '/sources/s9/unarchive',
        ),
      ).toBe(true),
    );
  });

  it('adds a note to a transfer', async () => {
    const { api } = await renderWithApi(
      <SourcesScreen today={today} />,
      routes(),
    );
    await fireEvent.press(
      await screen.findByRole('button', { name: 'Transfer' }),
    );
    await fireEvent.press(
      screen.getByRole('button', { name: 'From Cardmarket' }),
    );
    await fireEvent.press(screen.getByRole('button', { name: 'To Bank 1' }));
    await fireEvent.changeText(screen.getByLabelText('Amount'), '100');
    await fireEvent.changeText(screen.getByLabelText('Note'), 'Withdrawal');
    await fireEvent.press(
      screen.getByRole('button', { name: 'Save transfer' }),
    );
    await waitFor(() =>
      expect(
        api.calls.find((c) => c.method === 'POST' && c.path === '/transfers')
          ?.body,
      ).toMatchObject({ note: 'Withdrawal' }),
    );
  });
});
