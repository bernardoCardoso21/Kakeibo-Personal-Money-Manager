import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it } from 'vitest';
import { Toaster } from '@/components/ui/sonner';
import { API, server } from '@/test/server';
import { bank1, bank2, eur, renderWithApi } from '@/test/utils';
import { SourcesPage } from './SourcesPage';

function renderPage() {
  return renderWithApi(
    <>
      <SourcesPage />
      <Toaster />
    </>,
  );
}

describe('SourcesPage', () => {
  it('lists balances and the net worth of active sources', async () => {
    server.use(
      http.get(`${API}/sources`, ({ request }) => {
        const all =
          new URL(request.url).searchParams.get('includeArchived') === 'true';
        const archived = {
          ...bank2,
          balance: eur(5000),
          archivedAt: '2026-12-02T00:00:00Z',
        };
        return HttpResponse.json({ items: all ? [bank1, archived] : [bank1] });
      }),
    );
    renderPage();
    expect(await screen.findByLabelText('Bank 1 balance')).toHaveTextContent(
      /1000,00\s€/,
    );
    await userEvent.click(screen.getByLabelText('Show archived'));
    expect(await screen.findByText('Archived')).toBeInTheDocument();
    expect(
      screen.getByText(/Net worth 1000,00\s€ across 1 sources/),
    ).toBeInTheDocument();
  });

  it('archives a source', async () => {
    let archived = false;
    server.use(
      http.get(`${API}/sources`, () => HttpResponse.json({ items: [bank1] })),
      http.post(`${API}/sources/${bank1.id}/archive`, () => {
        archived = true;
        return HttpResponse.json({
          ...bank1,
          archivedAt: '2026-12-14T00:00:00Z',
        });
      }),
    );
    renderPage();
    await userEvent.click(
      await screen.findByRole('button', { name: 'Archive' }),
    );
    await waitFor(() => expect(archived).toBe(true));
  });

  it('tells the owner to archive when delete is refused', async () => {
    server.use(
      http.get(`${API}/sources`, () => HttpResponse.json({ items: [bank1] })),
      http.delete(`${API}/sources/${bank1.id}`, () =>
        HttpResponse.json(
          {
            type: 'about:blank',
            title: 'Conflict',
            status: 409,
            detail: 'archive it instead',
          },
          {
            status: 409,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
      ),
    );
    renderPage();
    await userEvent.click(
      await screen.findByRole('button', { name: 'Delete' }),
    );
    const dialog = await screen.findByRole('dialog');
    await userEvent.click(
      Array.from(dialog.querySelectorAll('button')).find(
        (b) => b.textContent === 'Delete',
      )!,
    );
    expect(await screen.findByText('archive it instead')).toBeInTheDocument();
  });
});
