import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { describe, expect, it, vi } from 'vitest';
import { API, server } from '@/test/server';
import { food, renderWithApi } from '@/test/utils';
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
