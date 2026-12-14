import { describe, expect, it } from 'vitest';
import { safeRedirect } from './redirect';

describe('safeRedirect', () => {
  it.each(['/', '/sources', '/transactions?type=expense', '/budgets#top'])(
    'keeps %s',
    (v) => {
      expect(safeRedirect(v)).toBe(v);
    },
  );

  it.each([
    'https://evil.com',
    '//evil.com',
    '/\\evil.com',
    '/\\/evil.com',
    'javascript:alert(1)',
    '/\tevil.com',
    '',
    undefined,
    42,
  ])('falls back to / for %j', (v) => {
    expect(safeRedirect(v)).toBe('/');
  });
});
