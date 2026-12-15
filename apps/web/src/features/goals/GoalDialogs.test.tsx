import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it, vi } from 'vitest';
import { API, server } from '@/test/server';
import { eur, renderWithApi } from '@/test/utils';
import { ContributionDialog } from './ContributionDialog';
import { GoalDialog } from './GoalDialog';
import { japan } from './goalFixtures';

describe('GoalDialog', () => {
  it('creates a goal with a deadline', async () => {
    let body: unknown;
    server.use(
      http.post(`${API}/goals`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json(japan, { status: 201 });
      }),
    );
    const onOpenChange = vi.fn();
    renderWithApi(<GoalDialog open onOpenChange={onOpenChange} />);
    await userEvent.type(screen.getByLabelText('Name'), 'Japan move');
    await userEvent.type(screen.getByLabelText('Target'), '5000');
    fireEvent.change(screen.getByLabelText('Deadline'), {
      target: { value: '2027-06-30' },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(body).toMatchObject({
      name: 'Japan move',
      target: eur(500000),
      deadline: '2027-06-30',
    });
  });

  it('requires a name and a target above zero', async () => {
    renderWithApi(<GoalDialog open onOpenChange={() => {}} />);
    await userEvent.type(screen.getByLabelText('Target'), '0');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Required')).toBeInTheDocument();
    expect(
      screen.getByText('Amount must be greater than zero'),
    ).toBeInTheDocument();
  });

  it('edits a goal and removes its deadline with null', async () => {
    let body: unknown;
    server.use(
      http.patch(`${API}/goals/${japan.id}`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json(japan);
      }),
    );
    const onOpenChange = vi.fn();
    renderWithApi(<GoalDialog open onOpenChange={onOpenChange} goal={japan} />);
    expect(screen.getByLabelText('Target')).toHaveValue('5000,00');
    fireEvent.change(screen.getByLabelText('Deadline'), {
      target: { value: '' },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(body).toMatchObject({
      name: 'Japan move',
      target: eur(500000),
      deadline: null,
    });
  });
});

describe('ContributionDialog', () => {
  function serveContribution() {
    const sent: unknown[] = [];
    server.use(
      http.post(
        `${API}/goals/${japan.id}/contributions`,
        async ({ request }) => {
          sent.push(await request.json());
          return HttpResponse.json(
            {
              id: 'k1',
              goalId: japan.id,
              amount: eur(1),
              date: '2026-12-15',
              createdAt: '2026-12-15T00:00:00Z',
            },
            { status: 201 },
          );
        },
      ),
    );
    return sent;
  }

  it('contributes a positive amount', async () => {
    const sent = serveContribution();
    const onOpenChange = vi.fn();
    renderWithApi(
      <ContributionDialog open onOpenChange={onOpenChange} goal={japan} />,
    );
    await userEvent.type(screen.getByLabelText('Amount'), '250');
    fireEvent.change(screen.getByLabelText('Date'), {
      target: { value: '2026-12-15' },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(sent).toEqual([{ amount: eur(25000), date: '2026-12-15' }]);
  });

  it('withdraws as a negative amount', async () => {
    const sent = serveContribution();
    const onOpenChange = vi.fn();
    renderWithApi(
      <ContributionDialog
        open
        onOpenChange={onOpenChange}
        goal={japan}
        direction="withdraw"
      />,
    );
    expect(screen.getByRole('radio', { name: 'Withdraw' })).toBeChecked();
    await userEvent.type(screen.getByLabelText('Amount'), '100');
    await userEvent.type(screen.getByLabelText('Note'), 'Flight');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(sent[0]).toMatchObject({ amount: eur(-10000), note: 'Flight' });
  });

  it('does not withdraw more than the goal holds', async () => {
    const sent = serveContribution();
    renderWithApi(
      <ContributionDialog
        open
        onOpenChange={() => {}}
        goal={japan}
        direction="withdraw"
      />,
    );
    await userEvent.type(screen.getByLabelText('Amount'), '1250,01');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText(/at most 1250,00/i)).toBeInTheDocument();
    expect(sent).toHaveLength(0);
  });

  it('only allows withdrawals from an archived goal', async () => {
    renderWithApi(
      <ContributionDialog
        open
        onOpenChange={() => {}}
        goal={{ ...japan, archivedAt: '2026-12-10T00:00:00Z' }}
      />,
    );
    expect(screen.getByRole('radio', { name: 'Add money' })).toBeDisabled();
    expect(screen.getByRole('radio', { name: 'Withdraw' })).toBeChecked();
  });
});
