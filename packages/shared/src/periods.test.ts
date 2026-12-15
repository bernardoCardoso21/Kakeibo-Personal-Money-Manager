import { describe, expect, it } from 'vitest';
import { periodKeyOf, periodLabel, shiftPeriod, weekStart } from './periods';

describe('weekStart', () => {
  it('returns the Monday of an ISO week', () => {
    expect(weekStart('2026-W51')).toBe('2026-12-14');
    expect(weekStart('2026-W01')).toBe('2025-12-29');
    expect(weekStart('2020-W53')).toBe('2020-12-28');
  });
});

describe('periodKeyOf', () => {
  it('maps a date to its day, ISO week and month keys', () => {
    expect(periodKeyOf('day', '2026-12-15')).toBe('2026-12-15');
    expect(periodKeyOf('week', '2026-12-15')).toBe('2026-W51');
    expect(periodKeyOf('week', '2027-01-01')).toBe('2026-W53');
    expect(periodKeyOf('month', '2026-12-15')).toBe('2026-12');
  });
});

describe('shiftPeriod', () => {
  it('moves days across month and year ends', () => {
    expect(shiftPeriod('day', '2026-12-31', 1)).toBe('2027-01-01');
    expect(shiftPeriod('day', '2026-03-01', -1)).toBe('2026-02-28');
  });

  it('moves ISO weeks across years with 52 and 53 weeks', () => {
    expect(shiftPeriod('week', '2026-W51', 1)).toBe('2026-W52');
    expect(shiftPeriod('week', '2026-W53', 1)).toBe('2027-W01');
    expect(shiftPeriod('week', '2027-W01', -1)).toBe('2026-W53');
    expect(shiftPeriod('week', '2025-W52', 1)).toBe('2026-W01');
  });

  it('moves months across years', () => {
    expect(shiftPeriod('month', '2026-12', 1)).toBe('2027-01');
    expect(shiftPeriod('month', '2026-01', -1)).toBe('2025-12');
  });
});

describe('periodLabel', () => {
  it('names each kind of period in English', () => {
    expect(periodLabel('day', '2026-12-15')).toBe('Tuesday, 15 December 2026');
    expect(periodLabel('week', '2026-W51')).toBe('Week 51 · 14–20 Dec 2026');
    expect(periodLabel('week', '2027-W01')).toBe('Week 1 · 4–10 Jan 2027');
    expect(periodLabel('week', '2026-W53')).toBe(
      'Week 53 · 28 Dec 2026 – 3 Jan 2027',
    );
    expect(periodLabel('month', '2026-12')).toBe('December 2026');
  });
});
