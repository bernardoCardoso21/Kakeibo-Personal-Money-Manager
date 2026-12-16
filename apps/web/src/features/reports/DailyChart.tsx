import type { Schemas } from '@kakeibo/api-client';
import { formatMoney } from '@kakeibo/shared';
import {
  Bar,
  CartesianGrid,
  ComposedChart,
  Line,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { shortDate } from '@/lib/amounts';

interface Point {
  date: string;
  day: number;
  spent: number;
  budget: number;
}

const euros = new Intl.NumberFormat('pt-PT', {
  style: 'currency',
  currency: 'EUR',
  notation: 'compact',
  maximumFractionDigits: 0,
});

function ChartTooltip({
  active,
  payload,
}: {
  active?: boolean;
  payload?: readonly { payload: Point }[];
}) {
  const point = payload?.[0]?.payload;
  if (!active || !point) return null;
  return (
    <div className="rounded-md border bg-card px-3 py-2 text-xs shadow-sm">
      <p className="font-medium">{shortDate(point.date)}</p>
      <p>Spent {formatMoney(Math.round(point.spent * 100))}</p>
      <p className="text-muted-foreground">
        Daily budget {formatMoney(Math.round(point.budget * 100))}
      </p>
    </div>
  );
}

export default function DailyChart({ days }: { days: Schemas['DayPoint'][] }) {
  const data: Point[] = days.map((d) => ({
    date: d.date,
    day: Number(d.date.slice(8)),
    spent: d.expense.amountCents / 100,
    budget: d.budget.amountCents / 100,
  }));
  const hasBudget = days.some((d) => d.budget.amountCents > 0);

  return (
    <div className="grid gap-2">
      <ul
        aria-label="Chart legend"
        className="flex gap-4 text-xs text-muted-foreground"
      >
        <li className="flex items-center gap-1.5">
          <span aria-hidden className="size-2.5 rounded-sm bg-chart-series" />
          Spent
        </li>
        {hasBudget ? (
          <li className="flex items-center gap-1.5">
            <span aria-hidden className="h-0.5 w-3 bg-foreground" />
            Daily budget
          </li>
        ) : null}
      </ul>
      <div aria-hidden className="h-64">
        <ResponsiveContainer width="100%" height="100%">
          <ComposedChart
            data={data}
            margin={{ top: 8, right: 8, bottom: 0, left: 0 }}
          >
            <CartesianGrid vertical={false} stroke="var(--chart-grid)" />
            <XAxis
              dataKey="day"
              tickLine={false}
              axisLine={{ stroke: 'var(--chart-axis)' }}
              tick={{ fill: 'var(--muted-foreground)', fontSize: 12 }}
              interval="preserveStartEnd"
            />
            <YAxis
              width="auto"
              tickLine={false}
              axisLine={false}
              tick={{ fill: 'var(--muted-foreground)', fontSize: 12 }}
              tickFormatter={(v: number) => euros.format(v)}
            />
            <Tooltip
              cursor={{ fill: 'var(--muted)' }}
              content={<ChartTooltip />}
            />
            <Bar
              dataKey="spent"
              fill="var(--chart-series)"
              radius={[4, 4, 0, 0]}
              maxBarSize={24}
              isAnimationActive={false}
            />
            {hasBudget ? (
              <Line
                dataKey="budget"
                type="linear"
                stroke="var(--foreground)"
                strokeWidth={2}
                dot={false}
                activeDot={false}
                isAnimationActive={false}
              />
            ) : null}
          </ComposedChart>
        </ResponsiveContainer>
      </div>
      <table className="sr-only">
        <caption>Daily spending</caption>
        <thead>
          <tr>
            <th scope="col">Day</th>
            <th scope="col">Spent</th>
            {hasBudget ? <th scope="col">Daily budget</th> : null}
          </tr>
        </thead>
        <tbody>
          {days.map((d) => (
            <tr key={d.date}>
              <th scope="row">{shortDate(d.date)}</th>
              <td>{formatMoney(d.expense.amountCents)}</td>
              {hasBudget ? <td>{formatMoney(d.budget.amountCents)}</td> : null}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
