import { describe, expect, it } from 'vitest';
import { changeLabel, chartSeries } from './trendSeries';
import { stream } from './trendFixtures';

describe('changeLabel', () => {
  it.each([
    [18.4, '+18% growing'],
    [-30, '\u221230% shrinking'],
    [-100, '\u2212100% shrinking'],
    [0, '0% steady'],
    [0.4, '0% steady'],
    [-0.4, '0% steady'],
    [undefined, 'Nothing to compare'],
  ])('says %s as "%s"', (percent, text) => {
    expect(changeLabel(percent)).toBe(text);
  });

  it('groups the digits of a very large change', () => {
    expect(changeLabel(1234567).replace(/\s/g, ' ')).toBe(
      '+1 234 567% growing',
    );
  });
});

describe('chartSeries', () => {
  it('keeps the API order and gives colours in a fixed order', () => {
    const series = chartSeries([
      stream(1, 'Salary', [100, 0]),
      stream(2, 'Metafy', [500, 500]),
    ]);
    expect(series.map((s) => [s.name, s.color, s.cents])).toEqual([
      ['Salary', 'var(--chart-1)', [100, 0]],
      ['Metafy', 'var(--chart-2)', [500, 500]],
    ]);
  });

  it('shows eight streams without grouping', () => {
    const series = chartSeries(
      Array.from({ length: 8 }, (_, i) => stream(i, `S${i}`, [i + 1])),
    );
    expect(series).toHaveLength(8);
    expect(series.at(-1)?.color).toBe('var(--chart-8)');
  });

  it('groups all but the eight largest as other streams', () => {
    const totals = [50, 1, 60, 70, 80, 2, 90, 100, 110, 120];
    const series = chartSeries(
      totals.map((c, i) => stream(i, `S${i}`, [c, 10 * c])),
    );
    expect(series.map((s) => s.name)).toEqual([
      'S0',
      'S2',
      'S3',
      'S4',
      'S6',
      'S7',
      'S8',
      'S9',
      'Other streams',
    ]);
    expect(series.at(-1)).toMatchObject({
      color: 'var(--muted-foreground)',
      cents: [3, 30],
    });
  });
});
