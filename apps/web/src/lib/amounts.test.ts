import { expect, it } from 'vitest';
import { compactEuros, monthYear } from './amounts';

it('gives neighbouring axis values different labels', () => {
  const labels = [0, 500, 1000, 1500, 2000].map((v) =>
    compactEuros(v).replace(/\s/g, ' '),
  );
  expect(labels).toEqual(['0 €', '500 €', '1 mil €', '1,5 mil €', '2 mil €']);
});

it('names a month with its year', () => {
  expect(monthYear('2026-01')).toBe('Jan 2026');
  expect(monthYear('2025-12')).toBe('Dec 2025');
});
