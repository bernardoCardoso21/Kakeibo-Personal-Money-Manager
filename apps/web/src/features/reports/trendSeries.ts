import type { Schemas } from '@kakeibo/api-client';

const MAX_SERIES = 8;
export const OTHER_COLOR = 'var(--muted-foreground)';

const whole = new Intl.NumberFormat('pt-PT', { maximumFractionDigits: 0 });

export interface ChartSeries {
  key: string;
  name: string;
  color: string;
  cents: number[];
}

export function changeLabel(percent: number | undefined): string {
  if (percent === undefined) return 'Nothing to compare';
  const rounded = Math.round(percent);
  if (rounded > 0) return `+${whole.format(rounded)}% growing`;
  if (rounded < 0) return `\u2212${whole.format(-rounded)}% shrinking`;
  return '0% steady';
}

const GAP = 2;

// A gap separates stacked segments; it is taken from the top so the bar still starts at the axis.
export function segmentBox(y: number, height: number, onTop: boolean) {
  const drawn = onTop ? height : Math.min(height, Math.max(1, height - GAP));
  return { y: y + height - drawn, height: drawn };
}

export function chartSeries(streams: Schemas['IncomeStream'][]): ChartSeries[] {
  const largest = new Set(
    [...streams]
      .sort((a, b) => b.total.amountCents - a.total.amountCents)
      .slice(0, MAX_SERIES),
  );
  const series = streams
    .filter((s) => largest.has(s))
    .map((s, i) => ({
      key: s.categoryId,
      name: s.name,
      color: `var(--chart-${i + 1})`,
      cents: s.byMonth.map((m) => m.amountCents),
    }));
  const rest = streams.filter((s) => !largest.has(s));
  if (rest.length > 0) {
    series.push({
      key: 'other',
      name: 'Other streams',
      color: OTHER_COLOR,
      cents: (rest[0]?.byMonth ?? []).map((_, month) =>
        rest.reduce((sum, s) => sum + (s.byMonth[month]?.amountCents ?? 0), 0),
      ),
    });
  }
  return series;
}
