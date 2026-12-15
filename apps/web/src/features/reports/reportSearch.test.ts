import { describe, expect, it } from 'vitest';
import { normalizeReportSearch, switchPeriodKind } from './reportSearch';

const today = '2026-12-15';

describe('normalizeReportSearch', () => {
  it('defaults to the current month', () => {
    expect(normalizeReportSearch({}, today)).toEqual({
      period: 'month',
      key: '2026-12',
    });
  });

  it('keeps valid keys for each kind', () => {
    expect(
      normalizeReportSearch({ period: 'day', key: '2026-02-28' }, today),
    ).toEqual({ period: 'day', key: '2026-02-28' });
    expect(
      normalizeReportSearch({ period: 'week', key: '2026-W53' }, today),
    ).toEqual({ period: 'week', key: '2026-W53' });
    expect(
      normalizeReportSearch({ period: 'month', key: '2025-01' }, today),
    ).toEqual({ period: 'month', key: '2025-01' });
  });

  it('replaces a key that is invalid for its kind with the current period', () => {
    expect(
      normalizeReportSearch({ period: 'day', key: '2026-02-30' }, today),
    ).toEqual({ period: 'day', key: '2026-12-15' });
    expect(
      normalizeReportSearch({ period: 'week', key: '2025-W53' }, today),
    ).toEqual({ period: 'week', key: '2026-W51' });
    expect(
      normalizeReportSearch({ period: 'month', key: '2026-13' }, today),
    ).toEqual({ period: 'month', key: '2026-12' });
    expect(
      normalizeReportSearch({ period: 'week', key: '2026-12' }, today),
    ).toEqual({ period: 'week', key: '2026-W51' });
  });

  it('falls back to month for an unknown period', () => {
    expect(
      normalizeReportSearch({ period: 'year', key: '2026' }, today),
    ).toEqual({ period: 'month', key: '2026-12' });
  });
});

describe('switchPeriodKind', () => {
  it('anchors on today when the current period contains it', () => {
    expect(
      switchPeriodKind({ period: 'month', key: '2026-12' }, 'week', today),
    ).toEqual({ period: 'week', key: '2026-W51' });
    expect(
      switchPeriodKind({ period: 'week', key: '2026-W51' }, 'day', today),
    ).toEqual({ period: 'day', key: '2026-12-15' });
  });

  it('anchors on the start of the period otherwise', () => {
    expect(
      switchPeriodKind({ period: 'month', key: '2026-03' }, 'week', today),
    ).toEqual({ period: 'week', key: '2026-W09' });
    expect(
      switchPeriodKind({ period: 'week', key: '2027-W01' }, 'month', today),
    ).toEqual({ period: 'month', key: '2027-01' });
    expect(
      switchPeriodKind({ period: 'day', key: '2026-06-30' }, 'month', today),
    ).toEqual({ period: 'month', key: '2026-06' });
  });
});
