import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { MAIN_ID, SkipLink } from './SkipLink';

describe('SkipLink', () => {
  it('is the first stop on Tab and moves focus to the main content', async () => {
    const user = userEvent.setup();
    render(
      <>
        <SkipLink />
        <nav>
          <a href="/x">Dashboard</a>
        </nav>
        <main id={MAIN_ID} tabIndex={-1}>
          Content
        </main>
      </>,
    );
    await user.tab();
    const skip = screen.getByRole('link', { name: 'Skip to content' });
    expect(skip).toHaveFocus();
    await user.keyboard('{Enter}');
    expect(screen.getByRole('main')).toHaveFocus();
  });
});
