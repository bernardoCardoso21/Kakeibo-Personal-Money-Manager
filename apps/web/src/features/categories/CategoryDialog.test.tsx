import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it, vi } from 'vitest';
import { API, server } from '@/test/server';
import { todayLocal } from '@kakeibo/shared';
import { food, renderWithApi, salary } from '@/test/utils';
import { CategoryDialog } from './CategoryDialog';

describe('CategoryDialog', () => {
  it('creates a category', async () => {
    let body: unknown;
    server.use(
      http.post(`${API}/categories`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json(
          { ...food, id: 'c', name: 'Gym', isSystem: false },
          { status: 201 },
        );
      }),
    );
    const onOpenChange = vi.fn();
    renderWithApi(<CategoryDialog open onOpenChange={onOpenChange} />);
    await userEvent.type(screen.getByLabelText('Name'), 'Gym');
    await userEvent.selectOptions(screen.getByLabelText('Kind'), 'expense');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false));
    expect(body).toMatchObject({ name: 'Gym', kind: 'expense' });
  });

  it('requires a name', async () => {
    renderWithApi(<CategoryDialog open onOpenChange={() => {}} />);
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Required')).toBeInTheDocument();
  });

  it('renames an existing category and locks its kind', async () => {
    let body: unknown;
    server.use(
      http.patch(`${API}/categories/${food.id}`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json({ ...food, name: 'Groceries' });
      }),
    );
    renderWithApi(
      <CategoryDialog open onOpenChange={() => {}} category={food} />,
    );
    expect(screen.getByLabelText('Kind')).toBeDisabled();
    const name = screen.getByLabelText('Name');
    await userEvent.clear(name);
    await userEvent.type(name, 'Groceries');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    await waitFor(() => expect(body).toMatchObject({ name: 'Groceries' }));
    expect(body).not.toHaveProperty('kind');
  });
});

describe('CategoryDialog tax settings', () => {
  const taxed = { ...salary, tax: { rateBps: 1150, from: '2026-06-15' } };

  function captureEdit(id: string) {
    const bodies: unknown[] = [];
    server.use(
      http.patch(`${API}/categories/${id}`, async ({ request }) => {
        bodies.push(await request.json());
        return HttpResponse.json(salary);
      }),
    );
    return bodies;
  }

  const save = () =>
    userEvent.click(screen.getByRole('button', { name: 'Save' }));

  it('sets a rate on an income category, from 1 January by default', async () => {
    const bodies = captureEdit(salary.id);
    renderWithApi(
      <CategoryDialog open onOpenChange={() => {}} category={salary} />,
    );
    expect(screen.queryByLabelText('Tax rate (%)')).not.toBeInTheDocument();
    await userEvent.click(
      screen.getByRole('checkbox', { name: 'Set aside for tax' }),
    );
    const from = `${todayLocal().slice(0, 4)}-01-01`;
    expect(screen.getByLabelText('Counts from')).toHaveValue(from);
    await userEvent.type(screen.getByLabelText('Tax rate (%)'), '25,5');
    await save();
    await waitFor(() =>
      expect(bodies).toEqual([
        expect.objectContaining({ tax: { rateBps: 2550, from } }),
      ]),
    );
  });

  it('says what is wrong with a rate and does not save', async () => {
    const bodies = captureEdit(salary.id);
    renderWithApi(
      <CategoryDialog open onOpenChange={() => {}} category={salary} />,
    );
    await userEvent.click(
      screen.getByRole('checkbox', { name: 'Set aside for tax' }),
    );
    await userEvent.type(screen.getByLabelText('Tax rate (%)'), '120');
    await save();
    expect(
      await screen.findByText(/rate from 0,01 to 100/),
    ).toBeInTheDocument();
    expect(bodies).toEqual([]);
  });

  it('shows the current rate and leaves it out of an unrelated edit', async () => {
    const bodies = captureEdit(salary.id);
    renderWithApi(
      <CategoryDialog open onOpenChange={() => {}} category={taxed} />,
    );
    expect(screen.getByLabelText('Tax rate (%)')).toHaveValue('11,5');
    expect(screen.getByLabelText('Counts from')).toHaveValue('2026-06-15');
    await userEvent.type(screen.getByLabelText('Name'), ' A');
    await save();
    await waitFor(() => expect(bodies).toHaveLength(1));
    expect(bodies[0]).not.toHaveProperty('tax');
  });

  it('clears the rate', async () => {
    const bodies = captureEdit(salary.id);
    renderWithApi(
      <CategoryDialog open onOpenChange={() => {}} category={taxed} />,
    );
    await userEvent.click(
      screen.getByRole('checkbox', { name: 'Set aside for tax' }),
    );
    await save();
    await waitFor(() =>
      expect(bodies).toEqual([expect.objectContaining({ tax: null })]),
    );
  });

  it('marks tax payments on a new expense category, and starts over when the kind changes', async () => {
    let body: unknown;
    server.use(
      http.post(`${API}/categories`, async ({ request }) => {
        body = await request.json();
        return HttpResponse.json(food, { status: 201 });
      }),
    );
    renderWithApi(<CategoryDialog open onOpenChange={() => {}} />);
    await userEvent.type(screen.getByLabelText('Name'), 'IRS');
    const kind = screen.getByLabelText('Kind');
    await userEvent.selectOptions(kind, 'income');
    await userEvent.click(
      screen.getByRole('checkbox', { name: 'Set aside for tax' }),
    );
    await userEvent.selectOptions(kind, 'expense');
    const payments = screen.getByRole('checkbox', {
      name: 'Counts as tax payments',
    });
    expect(payments).not.toBeChecked();
    await userEvent.click(payments);
    expect(screen.queryByLabelText('Tax rate (%)')).not.toBeInTheDocument();
    const from = screen.getByLabelText('Counts from');
    await userEvent.clear(from);
    await userEvent.type(from, '2026-07-01');
    await save();
    await waitFor(() =>
      expect(body).toMatchObject({
        kind: 'expense',
        tax: { from: '2026-07-01' },
      }),
    );
  });
});
