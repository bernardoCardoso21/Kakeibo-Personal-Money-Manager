import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it, vi } from 'vitest';
import { API, server } from '@/test/server';
import { bank1, eur, renderWithApi } from '@/test/utils';
import { AdjustDialog } from './AdjustDialog';
import { SourceDialog } from './SourceDialog';

describe('SourceDialog', () => {
  it('creates a source with the opening balance in cents', async () => {
    let body: unknown;
    server.use(
      http.post(`${API}/sources`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json(bank1, { status: 201 });
      }),
    );
    const onOpenChange = vi.fn();
    renderWithApi(<SourceDialog open onOpenChange={onOpenChange} />);
    await userEvent.type(screen.getByLabelText('Name'), 'Bank 1');
    await userEvent.selectOptions(screen.getByLabelText('Kind'), 'bank');
    await userEvent.type(screen.getByLabelText('Opening balance'), '1 000,00');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(body).toMatchObject({
      name: 'Bank 1',
      kind: 'bank',
      openingBalance: eur(100000),
    });
  });

  it('blocks an empty name and a bad amount on the client', async () => {
    let called = false;
    server.use(
      http.post(`${API}/sources`, () => {
        called = true;
        return HttpResponse.json(bank1);
      }),
    );
    renderWithApi(<SourceDialog open onOpenChange={() => {}} />);
    await userEvent.type(screen.getByLabelText('Opening balance'), 'abc');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Required')).toBeInTheDocument();
    expect(
      screen.getByText('Enter a valid amount, like 12,50'),
    ).toBeInTheDocument();
    expect(called).toBe(false);
  });

  it('edits an existing source', async () => {
    let body: unknown;
    server.use(
      http.patch(`${API}/sources/${bank1.id}`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json({ ...bank1, name: 'Main' });
      }),
    );
    renderWithApi(<SourceDialog open onOpenChange={() => {}} source={bank1} />);
    const name = screen.getByLabelText('Name');
    expect(name).toHaveValue('Bank 1');
    expect(screen.getByLabelText('Opening balance')).toHaveValue('1000,00');
    await userEvent.clear(name);
    await userEvent.type(name, 'Main');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(body).toMatchObject({ name: 'Main' }));
  });

  it('shows the Problem Details message when the API rejects', async () => {
    server.use(
      http.post(`${API}/sources`, () =>
        HttpResponse.json(
          {
            type: 'about:blank',
            title: 'Bad Request',
            status: 400,
            detail: 'name already used',
          },
          {
            status: 400,
            headers: { 'Content-Type': 'application/problem+json' },
          },
        ),
      ),
    );
    renderWithApi(<SourceDialog open onOpenChange={() => {}} />);
    await userEvent.type(screen.getByLabelText('Name'), 'Dup');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('name already used')).toBeInTheDocument();
  });
});

describe('AdjustDialog', () => {
  it('previews the difference and posts the actual balance', async () => {
    let body: unknown;
    server.use(
      http.post(`${API}/sources/${bank1.id}/adjust`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json({ source: { ...bank1, balance: eur(95000) } });
      }),
    );
    const onOpenChange = vi.fn();
    renderWithApi(
      <AdjustDialog open onOpenChange={onOpenChange} source={bank1} />,
    );
    await userEvent.type(screen.getByLabelText('Actual balance'), '950,00');
    expect(screen.getByText(/-50,00\s€/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Reconcile' }));
    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(body).toMatchObject({ actualBalance: eur(95000) });
  });

  it('requires a balance', async () => {
    renderWithApi(<AdjustDialog open onOpenChange={() => {}} source={bank1} />);
    await userEvent.click(screen.getByRole('button', { name: 'Reconcile' }));
    expect(
      await screen.findByText('Enter a valid amount, like 12,50'),
    ).toBeInTheDocument();
  });
});
