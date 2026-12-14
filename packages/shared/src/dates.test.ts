import { describe, expect, it } from 'vitest';
import {
  addDays,
  addMonths,
  currentMonth,
  daysInMonth,
  dayHeading,
  formatLocalDate,
  isoWeekKey,
  monthOf,
  todayLocal,
} from './dates';

describe('todayLocal', () => {
  it('uses the Lisbon calendar day, not UTC', () => {
    expect(todayLocal(new Date('2026-12-31T23:30:00Z'))).toBe('2026-12-31');
    expect(todayLocal(new Date('2026-06-30T23:30:00Z'))).toBe('2026-07-01');
  });

  it('accepts another time zone', () => {
    expect(todayLocal(new Date('2026-12-31T23:30:00Z'), 'Asia/Tokyo')).toBe(
      '2027-01-01',
    );
  });
});

describe('formatLocalDate', () => {
  it('formats the local calendar fields with zero padding', () => {
    expect(formatLocalDate(new Date(2026, 0, 5))).toBe('2026-01-05');
  });
});

describe('month helpers', () => {
  it('monthOf takes the prefix of a date', () => {
    expect(monthOf('2026-12-14')).toBe('2026-12');
  });

  it('currentMonth follows todayLocal', () => {
    expect(currentMonth(new Date('2026-12-31T23:59:00Z'))).toBe('2026-12');
    expect(currentMonth(new Date('2026-11-30T23:59:00Z'))).toBe('2026-11');
  });

  it.each([
    ['2026-12', 1, '2027-01'],
    ['2026-01', -1, '2025-12'],
    ['2026-03', 12, '2027-03'],
    ['2026-03', -15, '2024-12'],
  ])('addMonths(%s, %d) = %s', (m, n, expected) => {
    expect(addMonths(m, n)).toBe(expected);
  });

  it.each([
    ['2026-02', 28],
    ['2028-02', 29],
    ['2026-04', 30],
    ['2026-12', 31],
  ])('daysInMonth(%s) = %d', (m, expected) => {
    expect(daysInMonth(m)).toBe(expected);
  });
});

describe('addDays', () => {
  it('crosses month and year boundaries', () => {
    expect(addDays('2026-12-31', 1)).toBe('2027-01-01');
    expect(addDays('2026-03-01', -1)).toBe('2026-02-28');
    expect(addDays('2028-03-01', -1)).toBe('2028-02-29');
  });
});

describe('isoWeekKey', () => {
  it.each([
    ['2026-12-28', '2026-W53'],
    ['2027-01-03', '2026-W53'],
    ['2027-01-04', '2027-W01'],
    ['2026-12-14', '2026-W51'],
    ['2024-12-30', '2025-W01'],
    ['2021-01-01', '2020-W53'],
  ])('%s is in %s', (date, expected) => {
    expect(isoWeekKey(date)).toBe(expected);
  });
});

describe('dayHeading', () => {
  it('says Today and Yesterday', () => {
    expect(dayHeading('2026-12-14', '2026-12-14')).toBe('Today');
    expect(dayHeading('2026-12-13', '2026-12-14')).toBe('Yesterday');
  });

  it('spells out other days without shifting by time zone', () => {
    expect(dayHeading('2026-12-01', '2026-12-14')).toBe('Tuesday, 1 December');
    expect(dayHeading('2025-12-31', '2026-12-14')).toBe(
      'Wednesday, 31 December 2025',
    );
  });
});
