import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { http, HttpResponse } from 'msw';
import { beforeEach, describe, expect, it } from 'vitest';
import { API, server } from '@/test/server';
import { bank1, food, renderWithApi, salary } from '@/test/utils';
import { QuickAddProvider, useQuickAdd } from './QuickAdd';

beforeEach(() => {
  server.use(
    http.get(`${API}/sources`, () => HttpResponse.json({ items: [bank1] })),
    http.get(`${API}/categories`, ({ request }) => {
      const kind = new URL(request.url).searchParams.get('kind');
      return HttpResponse.json({
        items: kind === 'income' ? [salary] : [food],
      });
    }),
  );
});

function OpenButton() {
  const quickAdd = useQuickAdd();
  return <button onClick={quickAdd.open}>Add it</button>;
}

function renderShell() {
  return renderWithApi(
    <QuickAddProvider>
      <label>
        Search
        <input />
      </label>
      <OpenButton />
    </QuickAddProvider>,
  );
}

const dialog = () => screen.queryByRole('dialog', { name: 'New transaction' });

describe('QuickAdd', () => {
  it('opens the new transaction drawer on N, with focus on the amount', async () => {
    const user = userEvent.setup();
    renderShell();
    await user.keyboard('n');
    expect(dialog()).toBeInTheDocument();
    await waitFor(() => expect(screen.getByLabelText('Amount')).toHaveFocus());
  });

  it('opens on Shift+N too', async () => {
    const user = userEvent.setup();
    renderShell();
    await user.keyboard('N');
    expect(dialog()).toBeInTheDocument();
  });

  it('ignores N while typing in a field', async () => {
    const user = userEvent.setup();
    renderShell();
    await user.type(screen.getByLabelText('Search'), 'n');
    expect(screen.getByLabelText('Search')).toHaveValue('n');
    expect(dialog()).not.toBeInTheDocument();
  });

  it('ignores N with Ctrl, Meta or Alt', async () => {
    const user = userEvent.setup();
    renderShell();
    await user.keyboard('{Control>}n{/Control}{Meta>}n{/Meta}{Alt>}n{/Alt}');
    expect(dialog()).not.toBeInTheDocument();
  });

  it('opens from useQuickAdd', async () => {
    const user = userEvent.setup();
    renderShell();
    await user.click(screen.getByRole('button', { name: 'Add it' }));
    expect(dialog()).toBeInTheDocument();
  });

  it('does not type the N into the amount', async () => {
    const user = userEvent.setup();
    renderShell();
    await user.keyboard('n');
    await waitFor(() => expect(screen.getByLabelText('Amount')).toHaveFocus());
    expect(screen.getByLabelText('Amount')).toHaveValue('');
  });
});
