import type { Schemas } from '@kakeibo/api-client';
import { describe, expect, it } from 'vitest';
import { describeSchedule, isEnded } from './schedule';

const rule = (
  over: Partial<Schemas['RecurringRule']> = {},
): Schemas['RecurringRule'] => ({
  id: 'r1',
  type: 'expense',
  amount: { amountCents: 1399, currency: 'EUR' },
  sourceId: 's1',
  categoryId: 'c1',
  frequency: 'monthly',
  interval: 1,
  startDate: '2026-12-15',
  nextRunDate: '2027-01-15',
  paused: false,
  createdAt: '2026-12-01T00:00:00Z',
  updatedAt: '2026-12-01T00:00:00Z',
  ...over,
});

describe('describeSchedule', () => {
  it('describes daily rules', () => {
    expect(describeSchedule(rule({ frequency: 'daily' }))).toBe('Every day');
    expect(describeSchedule(rule({ frequency: 'daily', interval: 3 }))).toBe(
      'Every 3 days',
    );
  });

  it('describes weekly rules with the weekday or the start date weekday', () => {
    expect(describeSchedule(rule({ frequency: 'weekly', weekday: 1 }))).toBe(
      'Every week on Monday',
    );
    expect(describeSchedule(rule({ frequency: 'weekly', interval: 2 }))).toBe(
      'Every 2 weeks on Tuesday',
    );
  });

  it('describes monthly rules with the day or the start date day', () => {
    expect(describeSchedule(rule())).toBe('Every month on day 15');
    expect(describeSchedule(rule({ dayOfMonth: 31, interval: 3 }))).toBe(
      'Every 3 months on day 31',
    );
  });

  it('describes yearly rules with the start date month', () => {
    expect(describeSchedule(rule({ frequency: 'yearly' }))).toBe(
      'Every year on 15 December',
    );
    expect(describeSchedule(rule({ frequency: 'yearly', dayOfMonth: 1 }))).toBe(
      'Every year on 1 December',
    );
  });
});

describe('isEnded', () => {
  it('is ended when the next run falls after the end date', () => {
    expect(isEnded(rule({ endDate: '2027-01-14' }))).toBe(true);
    expect(isEnded(rule({ endDate: '2027-01-15' }))).toBe(false);
    expect(isEnded(rule())).toBe(false);
  });
});
