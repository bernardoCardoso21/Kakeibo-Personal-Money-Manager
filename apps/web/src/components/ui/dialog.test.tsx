import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { describe, expect, it } from 'vitest';
import { Dialog, DialogContent, DialogTitle, SheetContent } from './dialog';

function Harness({ sheet = false }: { sheet?: boolean }) {
  const [open, setOpen] = useState(false);
  const Content = sheet ? SheetContent : DialogContent;
  return (
    <>
      <button onClick={() => setOpen(true)}>Open it</button>
      <Dialog open={open} onOpenChange={setOpen}>
        <Content aria-describedby={undefined}>
          <DialogTitle>Title</DialogTitle>
          <button onClick={() => setOpen(false)}>Done</button>
        </Content>
      </Dialog>
    </>
  );
}

describe('controlled dialogs', () => {
  it.each([false, true])(
    'return focus to the opening button after Escape (sheet: %s)',
    async (sheet) => {
      const user = userEvent.setup();
      render(<Harness sheet={sheet} />);
      await user.click(screen.getByRole('button', { name: 'Open it' }));
      expect(screen.getByRole('dialog')).toBeInTheDocument();
      await user.keyboard('{Escape}');
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
      await waitFor(() =>
        expect(screen.getByRole('button', { name: 'Open it' })).toHaveFocus(),
      );
    },
  );

  it('returns focus to the opening button when closed from inside', async () => {
    const user = userEvent.setup();
    render(<Harness />);
    await user.click(screen.getByRole('button', { name: 'Open it' }));
    await user.click(screen.getByRole('button', { name: 'Done' }));
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Open it' })).toHaveFocus(),
    );
  });
});
