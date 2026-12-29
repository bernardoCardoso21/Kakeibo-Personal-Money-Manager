import { screen } from '@testing-library/react';
import { http, HttpResponse } from 'msw';
import { expect, it } from 'vitest';
import { API, server } from '@/test/server';
import { food, renderWithApi, salary } from '@/test/utils';
import { CategoriesPage } from './CategoriesPage';

it('shows which categories have tax settings', async () => {
  server.use(
    http.get(`${API}/categories`, () =>
      HttpResponse.json({
        items: [
          food,
          {
            ...food,
            id: 'irs',
            name: 'IRS',
            tax: { from: '2026-01-01' },
          },
          salary,
          {
            ...salary,
            id: 'metafy',
            name: 'Metafy',
            tax: { rateBps: 1150, from: '2026-01-01' },
          },
        ],
      }),
    ),
  );
  renderWithApi(<CategoriesPage />);
  const row = async (name: string) =>
    (await screen.findByText(name)).closest('li');
  expect(await row('IRS')).toHaveTextContent('Tax payments');
  expect(await row('Metafy')).toHaveTextContent('Tax 11,5%');
  expect(await row('Food')).not.toHaveTextContent('Tax');
  expect(await row('Salary')).not.toHaveTextContent('Tax');
});
