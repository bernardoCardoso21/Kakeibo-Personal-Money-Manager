import type { Schemas } from '@kakeibo/api-client';
import { formatMoney } from '@kakeibo/shared';
import {
  CartesianGrid,
  Line,
  LineChart,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { compactEuros, monthYear } from '@/lib/amounts';

const COMMITTED = 'var(--chart-1)';
const PROJECTED = 'var(--chart-2)';

interface Point {
  key: string;
  committed: number;
  projected: number;
}

function Swatch({ color, dashed }: { color: string; dashed?: boolean }) {
  return (
    <svg aria-hidden width="20" height="4" className="shrink-0">
      <line
        x1="0"
        x2="20"
        y1="2"
        y2="2"
        stroke={color}
        strokeWidth="2"
        strokeDasharray={dashed ? '5 3' : undefined}
      />
    </svg>
  );
}

function ChartTooltip({
  active,
  payload,
  projection,
}: {
  active?: boolean;
  payload?: readonly { payload: Point }[];
  projection: boolean;
}) {
  const point = payload?.[0]?.payload;
  if (!active || !point) return null;
  return (
    <div className="rounded-md border bg-card px-3 py-2 text-xs shadow-sm">
      <p className="font-medium">
        {point.key === 'Today' ? 'Today' : `End of ${monthYear(point.key)}`}
      </p>
      <p className="flex items-center gap-1.5">
        <Swatch color={COMMITTED} /> Committed only{' '}
        {formatMoney(point.committed)}
      </p>
      {projection ? (
        <p className="flex items-center gap-1.5">
          <Swatch color={PROJECTED} dashed /> With projection{' '}
          {formatMoney(point.projected)}
        </p>
      ) : null}
    </div>
  );
}

export default function ForecastChart({
  forecast,
}: {
  forecast: Schemas['Forecast'];
}) {
  const projection = forecast.averagedMonths > 0;
  const opening = forecast.openingBalance.amountCents;
  const data: Point[] = [
    { key: 'Today', committed: opening, projected: opening },
    ...forecast.months.map((m) => ({
      key: m.month,
      committed: m.committedBalance.amountCents,
      projected: m.balance.amountCents,
    })),
  ];
  const negative = data.some((p) => p.committed < 0 || p.projected < 0);
  const line = {
    type: 'linear',
    strokeWidth: 2,
    isAnimationActive: false,
    activeDot: { r: 5, stroke: 'var(--card)', strokeWidth: 2 },
  } as const;

  return (
    <div className="grid min-w-0 grid-cols-[minmax(0,1fr)] gap-2">
      <ul
        aria-label="Chart legend"
        className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground"
      >
        <li className="flex items-center gap-1.5">
          <Swatch color={COMMITTED} /> Committed only
        </li>
        {projection ? (
          <li className="flex items-center gap-1.5">
            <Swatch color={PROJECTED} dashed /> With projection (estimate)
          </li>
        ) : null}
      </ul>
      <div aria-hidden className="h-64">
        <ResponsiveContainer width="100%" height="100%">
          <LineChart
            data={data}
            margin={{ top: 8, right: 16, bottom: 0, left: 0 }}
            accessibilityLayer={false}
          >
            <CartesianGrid vertical={false} stroke="var(--chart-grid)" />
            <XAxis
              dataKey="key"
              tickLine={false}
              axisLine={{ stroke: 'var(--chart-axis)' }}
              tick={{ fill: 'var(--muted-foreground)', fontSize: 12 }}
              tickFormatter={(key: string) =>
                key === 'Today' ? key : monthYear(key).slice(0, 3)
              }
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
              cursor={{ stroke: 'var(--chart-axis)' }}
              content={<ChartTooltip projection={projection} />}
            />
            {negative ? (
              <ReferenceLine y={0} stroke="var(--muted-foreground)" />
            ) : null}
            <Line
              {...line}
              dataKey="committed"
              stroke={COMMITTED}
              dot={{ r: 4, fill: COMMITTED, stroke: 'var(--card)' }}
            />
            {projection ? (
              <Line
                {...line}
                dataKey="projected"
                stroke={PROJECTED}
                strokeDasharray="6 4"
                dot={{
                  r: 4,
                  fill: PROJECTED,
                  stroke: 'var(--card)',
                  strokeDasharray: '0',
                }}
              />
            ) : null}
          </LineChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
}
