import type { Schemas } from '@kakeibo/api-client';
import {
  formatMoney,
  periodKeyOf,
  periodLabel,
  shiftPeriod,
  todayLocal,
  useSummary,
  type PeriodKind,
} from '@kakeibo/shared';
import { useNavigate, useSearch } from '@tanstack/react-router';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import { lazy, Suspense, type ReactNode } from 'react';
import { errorMessage, FormError } from '@/components/form';
import { Meter } from '@/components/Meter';
import { PageHeader } from '@/components/page';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { StatusLabel } from '@/features/dashboard/IncomeBar';
import { shortDate } from '@/lib/amounts';
import { cn } from '@/lib/utils';
import { IncomeTrend } from './IncomeTrend';
import {
  normalizeReportSearch,
  switchPeriodKind,
  type ReportPeriod,
} from './reportSearch';

const DailyChart = lazy(() => import('./DailyChart'));

const KIND_LABEL: Record<PeriodKind, string> = {
  day: 'Day',
  week: 'Week',
  month: 'Month',
};

function Total({
  label,
  testId,
  children,
  className,
}: {
  label: string;
  testId: string;
  children: ReactNode;
  className?: string;
}) {
  return (
    <Card>
      <CardContent className="grid gap-1">
        <p className="text-sm text-muted-foreground">{label}</p>
        <p
          data-testid={testId}
          className={cn('text-2xl font-semibold', className)}
        >
          {children}
        </p>
      </CardContent>
    </Card>
  );
}

function PeriodBudget({ s }: { s: Schemas['PeriodSummary'] }) {
  const unset = s.budget.amountCents === 0;
  return (
    <Card data-testid="period-budget">
      <CardHeader>
        <CardTitle>Budget vs spent</CardTitle>
      </CardHeader>
      <CardContent className="grid gap-3">
        <p className="text-sm text-muted-foreground">
          <span className="text-xl font-semibold text-foreground">
            {formatMoney(s.spent)}
          </span>
          {unset ? ' spent' : ` of ${formatMoney(s.budget)}`}
        </p>
        {unset ? (
          <p className="text-sm">No budget set for this period.</p>
        ) : (
          <>
            <Meter percent={s.percent} status={s.status} label="Budget used" />
            <div className="flex items-center justify-between gap-2 text-sm">
              <span
                className={cn(
                  s.remaining.amountCents < 0 && 'text-destructive',
                )}
              >
                {s.remaining.amountCents < 0
                  ? `${formatMoney(-s.remaining.amountCents)} over`
                  : `${formatMoney(s.remaining)} left`}
              </span>
              <StatusLabel status={s.status} />
            </div>
          </>
        )}
      </CardContent>
    </Card>
  );
}

function CategoryBreakdown({ items }: { items: Schemas['CategoryAmount'][] }) {
  const sorted = [...items].sort(
    (a, b) => b.amount.amountCents - a.amount.amountCents,
  );
  const max = sorted[0]?.amount.amountCents ?? 0;
  return (
    <Card>
      <CardHeader>
        <CardTitle>Spending by category</CardTitle>
      </CardHeader>
      <CardContent>
        {sorted.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            No spending in this period.
          </p>
        ) : (
          <table aria-label="Spending by category" className="w-full text-sm">
            <thead className="sr-only">
              <tr>
                <th>Category</th>
                <th>Share of spending</th>
                <th>Amount</th>
                <th>Percent</th>
              </tr>
            </thead>
            <tbody>
              {sorted.map((c) => (
                <tr key={c.categoryId}>
                  <td className="py-1.5 pr-3 whitespace-nowrap">
                    <span className="flex items-center gap-2">
                      <span
                        aria-hidden
                        className="size-2.5 rounded-full"
                        style={{ backgroundColor: c.color }}
                      />
                      {c.name}
                    </span>
                  </td>
                  <td className="w-full py-1.5 pr-3">
                    <div aria-hidden className="h-3">
                      <div
                        className="h-full rounded-r-sm"
                        style={{
                          width: `${max > 0 ? Math.max(1, (c.amount.amountCents / max) * 100) : 0}%`,
                          backgroundColor: c.color,
                        }}
                      />
                    </div>
                  </td>
                  <td className="tabular py-1.5 pr-3 text-right font-medium whitespace-nowrap">
                    {formatMoney(c.amount)}
                  </td>
                  <td className="tabular py-1.5 text-right whitespace-nowrap text-muted-foreground">
                    {Math.round(c.percent)}%
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </CardContent>
    </Card>
  );
}

function DailySeries({ days }: { days: Schemas['DayPoint'][] }) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>Daily spending</CardTitle>
      </CardHeader>
      <CardContent className="grid gap-3">
        <Suspense fallback={<div className="h-64" />}>
          <DailyChart days={days} />
        </Suspense>
        <details>
          <summary className="cursor-pointer text-sm font-medium text-primary">
            Show as table
          </summary>
          <table aria-label="Daily spending" className="mt-2 w-full text-sm">
            <thead>
              <tr className="text-left text-muted-foreground">
                <th className="py-1 font-medium">Day</th>
                <th className="py-1 text-right font-medium">Spent</th>
                <th className="py-1 text-right font-medium">Budget</th>
              </tr>
            </thead>
            <tbody>
              {days.map((d) => (
                <tr key={d.date} className="border-t">
                  <td className="py-1">{shortDate(d.date)}</td>
                  <td className="tabular py-1 text-right">
                    {formatMoney(d.expense)}
                  </td>
                  <td className="tabular py-1 text-right text-muted-foreground">
                    {formatMoney(d.budget)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </details>
      </CardContent>
    </Card>
  );
}

export function ReportsPage() {
  const today = todayLocal();
  const search = useSearch({ strict: false });
  const navigate = useNavigate();
  const current = normalizeReportSearch(search, today);
  const summary = useSummary({ kind: current.period, key: current.key });
  const s = summary.data;

  const go = (next: ReportPeriod) => navigate({ to: '/reports', search: next });
  const kindWord = current.period;
  const isCurrent = periodKeyOf(current.period, today) === current.key;

  return (
    <div>
      <PageHeader title="Reports" />

      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div
          role="radiogroup"
          aria-label="Period"
          className="inline-flex rounded-lg border bg-card p-0.5"
        >
          {(['day', 'week', 'month'] as const).map((kind) => (
            <button
              key={kind}
              type="button"
              role="radio"
              aria-checked={current.period === kind}
              onClick={() => go(switchPeriodKind(current, kind, today))}
              className={cn(
                'rounded-md px-3 py-1.5 text-sm font-medium',
                current.period === kind
                  ? 'bg-primary text-primary-foreground'
                  : 'text-muted-foreground hover:bg-muted',
              )}
            >
              {KIND_LABEL[kind]}
            </button>
          ))}
        </div>
        <div className="flex items-center gap-1">
          <Button
            variant="ghost"
            size="icon"
            aria-label={`Previous ${kindWord}`}
            onClick={() =>
              go({
                ...current,
                key: shiftPeriod(current.period, current.key, -1),
              })
            }
          >
            <ChevronLeft />
          </Button>
          <h2 className="min-w-48 text-center font-semibold">
            {periodLabel(current.period, current.key)}
          </h2>
          <Button
            variant="ghost"
            size="icon"
            aria-label={`Next ${kindWord}`}
            onClick={() =>
              go({
                ...current,
                key: shiftPeriod(current.period, current.key, 1),
              })
            }
          >
            <ChevronRight />
          </Button>
          {!isCurrent ? (
            <Button
              variant="outline"
              size="sm"
              onClick={() =>
                go({
                  period: current.period,
                  key: periodKeyOf(current.period, today),
                })
              }
            >
              {current.period === 'day' ? 'Today' : `This ${kindWord}`}
            </Button>
          ) : null}
        </div>
      </div>

      {summary.isError ? (
        <FormError message={errorMessage(summary.error)} />
      ) : !s ? (
        <p className="text-sm text-muted-foreground">Loading…</p>
      ) : (
        <div className="grid gap-4">
          <div className="grid gap-4 sm:grid-cols-3">
            <Total label="Income" testId="total-income">
              {formatMoney(s.income)}
            </Total>
            <Total label="Expenses" testId="total-expense">
              {formatMoney(s.expense)}
            </Total>
            <Total
              label="Net"
              testId="total-net"
              className={cn(s.net.amountCents < 0 && 'text-destructive')}
            >
              {formatMoney(s.net)}
            </Total>
          </div>
          <div className="grid gap-4 lg:grid-cols-2">
            <PeriodBudget s={s} />
            <CategoryBreakdown items={s.byCategory} />
          </div>
          {current.period !== 'day' ? <DailySeries days={s.byDay} /> : null}
        </div>
      )}
      {current.period === 'month' ? (
        <div className="mt-4">
          <IncomeTrend end={current.key} />
        </div>
      ) : null}
    </div>
  );
}
