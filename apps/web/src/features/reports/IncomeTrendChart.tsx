import { formatMoney } from '@kakeibo/shared';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Rectangle,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
  type BarShapeProps,
} from 'recharts';
import { compactEuros, monthYear } from '@/lib/amounts';
import { segmentBox, type ChartSeries } from './trendSeries';

interface Point {
  month: string;
  cents: number[];
}

function ChartTooltip({
  active,
  payload,
  series,
}: {
  active?: boolean;
  payload?: readonly { payload: Point }[];
  series: ChartSeries[];
}) {
  const point = payload?.[0]?.payload;
  if (!active || !point) return null;
  return (
    <div className="max-w-64 rounded-md border bg-card px-3 py-2 text-xs shadow-sm">
      <p className="font-medium">{monthYear(point.month)}</p>
      <p>Income {formatMoney(point.cents.reduce((a, b) => a + b, 0))}</p>
      <ul className="mt-1 grid grid-cols-[minmax(0,1fr)] gap-0.5 text-muted-foreground">
        {series.map((s, i) =>
          point.cents[i] ? (
            <li key={s.key} className="flex items-center gap-1.5">
              <span
                className="size-2.5 shrink-0 rounded-sm"
                style={{ backgroundColor: s.color }}
              />
              <span className="min-w-0 truncate">{s.name}</span>
              <span className="tabular ml-auto shrink-0 pl-2 whitespace-nowrap">
                {formatMoney(point.cents[i])}
              </span>
            </li>
          ) : null,
        )}
      </ul>
    </div>
  );
}

function Segment({ index, ...props }: BarShapeProps & { index: number }) {
  const { cents } = props.payload as Point;
  if (!cents[index]) return null;
  const onTop = cents.slice(index + 1).every((c) => c === 0);
  return (
    <Rectangle
      x={props.x}
      width={props.width}
      {...segmentBox(Number(props.y), Number(props.height), onTop)}
      fill={props.fill}
      radius={onTop ? [4, 4, 0, 0] : 0}
    />
  );
}

export default function IncomeTrendChart({
  months,
  series,
}: {
  months: string[];
  series: ChartSeries[];
}) {
  const data: Point[] = months.map((month, i) => ({
    month,
    cents: series.map((s) => s.cents[i] ?? 0),
  }));

  return (
    <div className="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-2">
      <ul
        aria-label="Chart legend"
        className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground"
      >
        {series.map((s) => (
          <li key={s.key} className="flex max-w-full items-center gap-1.5">
            <span
              aria-hidden
              className="size-2.5 shrink-0 rounded-sm"
              style={{ backgroundColor: s.color }}
            />
            <span className="min-w-0 truncate" title={s.name}>
              {s.name}
            </span>
          </li>
        ))}
      </ul>
      <div aria-hidden className="h-64">
        <ResponsiveContainer width="100%" height="100%">
          <BarChart
            data={data}
            margin={{ top: 8, right: 8, bottom: 0, left: 0 }}
            accessibilityLayer={false}
          >
            <CartesianGrid vertical={false} stroke="var(--chart-grid)" />
            <XAxis
              dataKey="month"
              tickLine={false}
              axisLine={{ stroke: 'var(--chart-axis)' }}
              tick={{ fill: 'var(--muted-foreground)', fontSize: 12 }}
              tickFormatter={(month: string) => monthYear(month).slice(0, 3)}
              interval="preserveStartEnd"
            />
            <YAxis
              width="auto"
              tickLine={false}
              axisLine={false}
              tick={{ fill: 'var(--muted-foreground)', fontSize: 12 }}
              tickFormatter={(cents: number) => compactEuros(cents / 100)}
            />
            <Tooltip
              cursor={{ fill: 'var(--muted)' }}
              content={<ChartTooltip series={series} />}
            />
            {series.map((s, i) => (
              <Bar
                key={s.key}
                dataKey={(p: Point) => p.cents[i] ?? 0}
                stackId="income"
                fill={s.color}
                maxBarSize={32}
                isAnimationActive={false}
                shape={(props: BarShapeProps) => (
                  <Segment {...props} index={i} />
                )}
              />
            ))}
          </BarChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
}
