import type { Schemas } from '@kakeibo/api-client';
import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { delay, http, HttpResponse } from 'msw';
import { describe, expect, it, vi } from 'vitest';
import { API, server } from '@/test/server';
import { bank1, eur, food, renderWithApi, salary } from '@/test/utils';
import { RecurringDialog } from './RecurringDialog';

const netflix: Schemas['RecurringRule'] = {
  id: 'r1',
  type: 'expense',
  amount: eur(1399),
  sourceId: bank1.id,
  categoryId: food.id,
  note: 'Netflix',
  frequency: 'monthly',
  interval: 1,
  dayOfMonth: 15,
  startDate: '2026-12-15',
  endDate: '2027-12-31',
  nextRunDate: '2027-01-15',
  paused: false,
  createdAt: '2026-12-01T00:00:00Z',
  updatedAt: '2026-12-01T00:00:00Z',
};

function serveLookups() {
  server.use(
    http.get(`${API}/sources`, () => HttpResponse.json({ items: [bank1] })),
    http.get(`${API}/categories`, ({ request }) => {
      const kind = new URL(request.url).searchParams.get('kind');
      const all = [food, salary];
      return HttpResponse.json({
        items: kind ? all.filter((c) => c.kind === kind) : all,
      });
    }),
  );
}

describe('RecurringDialog', () => {
  it('creates a monthly expense', async () => {
    serveLookups();
    let body: unknown;
    server.use(
      http.post(`${API}/recurring`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json(netflix, { status: 201 });
      }),
    );
    const onOpenChange = vi.fn();
    renderWithApi(<RecurringDialog open onOpenChange={onOpenChange} />);
    await userEvent.type(screen.getByLabelText('Amount'), '13,99');
    await userEvent.selectOptions(
      await screen.findByLabelText('Source'),
      await screen.findByRole('option', { name: 'Bank 1' }),
    );
    await userEvent.selectOptions(
      screen.getByLabelText('Category'),
      await screen.findByRole('option', { name: 'Food' }),
    );
    await userEvent.selectOptions(screen.getByLabelText('Repeats'), 'monthly');
    await userEvent.type(screen.getByLabelText('Day of month'), '15');
    const start = screen.getByLabelText('Start date');
    await userEvent.clear(start);
    await userEvent.type(start, '2026-12-15');
    await userEvent.type(screen.getByLabelText('Note'), 'Netflix');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(body).toEqual({
      type: 'expense',
      amount: eur(1399),
      sourceId: bank1.id,
      categoryId: food.id,
      frequency: 'monthly',
      interval: 1,
      dayOfMonth: 15,
      startDate: '2026-12-15',
      note: 'Netflix',
    });
  });

  it('shows a weekday picker for weekly rules instead of the day of month', async () => {
    serveLookups();
    renderWithApi(<RecurringDialog open onOpenChange={() => {}} />);
    await userEvent.selectOptions(screen.getByLabelText('Repeats'), 'weekly');
    expect(screen.getByLabelText('Weekday')).toBeInTheDocument();
    expect(screen.queryByLabelText('Day of month')).not.toBeInTheDocument();
    await userEvent.selectOptions(screen.getByLabelText('Repeats'), 'daily');
    expect(screen.queryByLabelText('Weekday')).not.toBeInTheDocument();
  });

  it('asks for an income kind and offers income categories for income rules', async () => {
    serveLookups();
    renderWithApi(<RecurringDialog open onOpenChange={() => {}} />);
    await userEvent.selectOptions(screen.getByLabelText('Type'), 'income');
    expect(
      await screen.findByRole('option', { name: 'Salary' }),
    ).toBeInTheDocument();
    expect(
      screen.queryByRole('option', { name: 'Food' }),
    ).not.toBeInTheDocument();
    await userEvent.type(screen.getByLabelText('Amount'), '1500');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(
      await screen.findByText('Choose regular or extra'),
    ).toBeInTheDocument();
  });

  it('edits a rule: type and start date are fixed, cleared fields are sent as null', async () => {
    serveLookups();
    let body: unknown;
    server.use(
      http.patch(`${API}/recurring/${netflix.id}`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json(netflix);
      }),
    );
    const onOpenChange = vi.fn();
    renderWithApi(
      <RecurringDialog open onOpenChange={onOpenChange} rule={netflix} />,
    );
    expect(await screen.findByLabelText('Type')).toBeDisabled();
    expect(screen.getByLabelText('Start date')).toBeDisabled();
    expect(screen.getByLabelText('Amount')).toHaveValue('13,99');
    await screen.findByRole('option', { name: 'Bank 1' });
    await userEvent.clear(screen.getByLabelText('End date'));
    await userEvent.clear(screen.getByLabelText('Note'));
    await userEvent.clear(screen.getByLabelText('Day of month'));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(body).toEqual({
      amount: eur(1399),
      sourceId: bank1.id,
      categoryId: food.id,
      frequency: 'monthly',
      interval: 1,
      dayOfMonth: null,
      weekday: null,
      endDate: null,
      note: null,
    });
  });

  it('keeps the rule source and category when the lists load after the form', async () => {
    server.use(
      http.get(`${API}/sources`, async () => {
        await delay(150);
        return HttpResponse.json({ items: [bank1] });
      }),
      http.get(`${API}/categories`, async () => {
        await delay(300);
        return HttpResponse.json({ items: [food] });
      }),
    );
    renderWithApi(
      <RecurringDialog open onOpenChange={() => {}} rule={netflix} />,
    );
    await waitFor(() =>
      expect(screen.getByLabelText('Category')).toHaveValue(food.id),
    );
    expect(screen.getByLabelText('Source')).toHaveValue(bank1.id);
  });

  it('shows the API error when saving fails', async () => {
    serveLookups();
    server.use(
      http.patch(`${API}/recurring/${netflix.id}`, () =>
        HttpResponse.json(
          {
            type: 'about:blank',
            title: 'Conflict',
            status: 409,
            detail: 'source is archived',
          },
          { status: 409 },
        ),
      ),
    );
    renderWithApi(
      <RecurringDialog open onOpenChange={() => {}} rule={netflix} />,
    );
    await screen.findByRole('option', { name: 'Bank 1' });
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('source is archived')).toBeInTheDocument();
  });
});
