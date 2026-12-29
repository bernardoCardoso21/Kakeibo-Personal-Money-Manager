import type { Schemas } from '@kakeibo/api-client';
import { formatMoney, useIncomeTrend } from '@kakeibo/shared';
import { lazy, Suspense } from 'react';
import { errorMessage } from '@/components/form';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { RetryError } from '@/features/imports/RetryError';
import { monthYear } from '@/lib/amounts';
import { changeLabel, chartSeries, OTHER_COLOR } from './trendSeries';

const IncomeTrendChart = lazy(() => import('./IncomeTrendChart'));

function MonthsTable({ trend }: { trend: Schemas['IncomeTrend'] }) {
  return (
    <details className="min-w-0">
      <summary className="cursor-pointer text-sm font-medium text-primary">
        Show months as table
      </summary>
      <div
        role="region"
        aria-label="Income by month, scrollable"
        tabIndex={0}
        className="mt-2 overflow-x-auto"
      >
        <table aria-label="Income by month" className="w-full text-sm">
          <thead>
            <tr className="text-left text-muted-foreground">
              <th className="py-1 pr-3 font-medium">Month</th>
              {trend.streams.map((s) => (
                <th
                  key={s.categoryId}
                  title={s.name}
                  className="max-w-40 truncate py-1 pl-3 text-right font-medium"
                >
                  {s.name}
                </th>
              ))}
              <th className="py-1 pl-3 text-right font-medium">Total</th>
            </tr>
          </thead>
          <tbody>
            {trend.months.map((month, i) => (
              <tr key={month} className="border-t">
                <td className="py-1 pr-3 whitespace-nowrap">
                  {monthYear(month)}
                </td>
                {trend.streams.map((s) => (
                  <td
                    key={s.categoryId}
                    className="tabular py-1 pl-3 text-right whitespace-nowrap"
                  >
                    {formatMoney(s.byMonth[i] ?? 0)}
                  </td>
                ))}
                <td className="tabular py-1 pl-3 text-right font-medium whitespace-nowrap">
                  {formatMoney(
                    trend.streams.reduce(
                      (sum, s) => sum + (s.byMonth[i]?.amountCents ?? 0),
                      0,
                    ),
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </details>
  );
}

function Streams({ trend }: { trend: Schemas['IncomeTrend'] }) {
  const series = chartSeries(trend.streams);
  const colors = new Map(series.map((s) => [s.key, s.color]));
  const sorted = [...trend.streams].sort(
    (a, b) => b.total.amountCents - a.total.amountCents,
  );
  return (
    <>
      <Suspense fallback={<div className="h-64" />}>
        <IncomeTrendChart months={trend.months} series={series} />
      </Suspense>
      <div className="grid min-w-0 gap-2">
        <div
          role="region"
          aria-label="Income by stream, scrollable"
          tabIndex={0}
          className="overflow-x-auto"
        >
          <table
            aria-label="Income by stream"
            className="w-full text-xs sm:text-sm"
          >
            <thead>
              <tr className="text-left align-bottom text-muted-foreground">
                <th className="py-1 font-medium">Stream</th>
                <th className="py-1 pl-3 text-right font-medium">Total</th>
                <th className="py-1 pl-3 text-right font-medium">
                  Monthly average
                </th>
                <th className="py-1 pl-3 text-right font-medium">Change</th>
              </tr>
            </thead>
            <tbody>
              {sorted.map((s) => (
                <tr key={s.categoryId} className="border-t">
                  <td className="py-1.5">
                    <span className="flex items-center gap-2">
                      <span
                        aria-hidden
                        className="size-2.5 shrink-0 rounded-sm"
                        style={{
                          backgroundColor:
                            colors.get(s.categoryId) ?? OTHER_COLOR,
                        }}
                      />
                      <span
                        title={s.name}
                        className="line-clamp-2 max-w-28 break-words sm:max-w-none sm:[overflow-wrap:anywhere]"
                      >
                        {s.name}
                      </span>
                    </span>
                  </td>
                  <td className="tabular py-1.5 pl-3 text-right font-medium whitespace-nowrap">
                    {formatMoney(s.total)}
                  </td>
                  <td className="tabular py-1.5 pl-3 text-right whitespace-nowrap">
                    {s.average ? formatMoney(s.average) : '—'}
                  </td>
                  <td className="tabular py-1.5 pl-3 text-right">
                    {changeLabel(s.changePercent)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <p className="text-xs text-muted-foreground">
          Averages use finished months only, and a month without income counts
          as 0. Change compares the last 3 finished months with the 3 before
          them.
        </p>
      </div>
      <MonthsTable trend={trend} />
    </>
  );
}

export function IncomeTrend({ end }: { end: string }) {
  const query = useIncomeTrend(end);
  const trend = query.data;
  return (
    <Card>
      <CardHeader>
        <CardTitle>Income by stream</CardTitle>
        {trend ? (
          <p className="text-sm text-muted-foreground">
            {monthYear(trend.start)} – {monthYear(trend.end)}
          </p>
        ) : null}
      </CardHeader>
      <CardContent className="grid gap-4">
        {query.isError ? (
          <RetryError
            message={errorMessage(query.error)}
            onRetry={() => void query.refetch()}
          />
        ) : !trend ? (
          <p className="text-sm text-muted-foreground">Loading…</p>
        ) : trend.streams.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            No income in these {trend.months.length} months.
          </p>
        ) : (
          <Streams trend={trend} />
        )}
      </CardContent>
    </Card>
  );
}
