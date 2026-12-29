import type { Schemas } from '@kakeibo/api-client';
import { formatMoney, useForecast } from '@kakeibo/shared';
import { useNavigate, useSearch } from '@tanstack/react-router';
import { lazy, Suspense } from 'react';
import { errorMessage } from '@/components/form';
import { PageHeader } from '@/components/page';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { RetryError } from '@/features/imports/RetryError';
import { monthYear, shortDate, signedAmount } from '@/lib/amounts';
import { useLookups } from '@/lib/lookups';
import { cn } from '@/lib/utils';
import { MONTH_CHOICES, normalizeMonths } from './forecastSearch';

const ForecastChart = lazy(() => import('./ForecastChart'));

type Forecast = Schemas['Forecast'];
type ForecastMonth = Schemas['ForecastMonth'];

function Balance({
  label,
  money,
  testId,
}: {
  label: string;
  money: Schemas['Money'];
  testId: string;
}) {
  return (
    <Card>
      <CardContent className="grid gap-1">
        <p className="text-sm text-muted-foreground">{label}</p>
        <p
          data-testid={testId}
          className={cn(
            'text-2xl font-semibold break-words',
            money.amountCents < 0 && 'text-destructive',
          )}
        >
          {formatMoney(money)}
        </p>
      </CardContent>
    </Card>
  );
}

function Balances({ forecast }: { forecast: Forecast }) {
  const last = forecast.months[forecast.months.length - 1];
  if (!last) return null;
  const end = `End of ${monthYear(last.month)}`;
  return (
    <div className="grid gap-4 sm:grid-cols-3">
      <Balance
        label="Today"
        money={forecast.openingBalance}
        testId="balance-today"
      />
      <Balance
        label={`${end}, committed only`}
        money={last.committedBalance}
        testId="balance-committed"
      />
      {forecast.averagedMonths > 0 ? (
        <Balance
          label={`${end}, with projection`}
          money={last.balance}
          testId="balance-projected"
        />
      ) : null}
    </div>
  );
}

function ProjectionNote({ forecast }: { forecast: Forecast }) {
  const { averagedMonths: n, averageIncome, averageExpense } = forecast;
  return (
    <p
      data-testid="projection-note"
      className="text-xs text-muted-foreground [overflow-wrap:anywhere]"
    >
      {n > 0 && averageIncome && averageExpense
        ? `Projected amounts are an estimate: your average over the last ${
            n === 1 ? 'complete month' : `${n} complete months`
          } (${formatMoney(averageIncome)} in and ${formatMoney(averageExpense)} out per month), without recurring items, less what you already entered for the month. A bill you recently turned into a recurring item can count in both for up to 3 months.`
        : 'No projection yet: it needs one full month of income and expenses entered outside recurring items. Until then, only committed amounts are shown.'}
    </p>
  );
}

const AMOUNT = 'tabular py-1.5 pl-4 text-right whitespace-nowrap';
const GROUP = 'border-b py-1 text-center font-medium whitespace-nowrap';
const HEAD = 'py-1 pl-4 text-right font-medium whitespace-nowrap';

function MonthsTable({ forecast }: { forecast: Forecast }) {
  const projection = forecast.averagedMonths > 0;
  return (
    <div
      role="region"
      aria-label="Forecast by month, scrollable"
      tabIndex={0}
      className="overflow-x-auto"
    >
      <table aria-label="Forecast by month" className="w-full text-sm">
        <thead className="text-muted-foreground">
          <tr>
            <td className="sticky left-0 bg-card" />
            <th colSpan={2} scope="colgroup" className={GROUP}>
              Committed
            </th>
            {projection ? (
              <th colSpan={2} scope="colgroup" className={GROUP}>
                Projected (estimate)
              </th>
            ) : null}
            <th colSpan={projection ? 2 : 1} scope="colgroup" className={GROUP}>
              Closing balance
            </th>
          </tr>
          <tr>
            <th
              scope="col"
              className="sticky left-0 bg-card py-1 pr-2 text-left font-medium"
            >
              Month
            </th>
            <th scope="col" className={HEAD}>
              In
            </th>
            <th scope="col" className={HEAD}>
              Out
            </th>
            {projection ? (
              <>
                <th scope="col" className={HEAD}>
                  In
                </th>
                <th scope="col" className={HEAD}>
                  Out
                </th>
              </>
            ) : null}
            <th scope="col" className={HEAD}>
              Committed only
            </th>
            {projection ? (
              <th scope="col" className={HEAD}>
                With projection
              </th>
            ) : null}
          </tr>
        </thead>
        <tbody>
          {forecast.months.map((m, i) => (
            <tr key={m.month} className="border-t">
              <th
                scope="row"
                className="sticky left-0 bg-card py-1.5 pr-2 text-left font-normal whitespace-nowrap"
              >
                {monthYear(m.month)}
                {i === 0 ? (
                  <span className="block text-xs text-muted-foreground">
                    rest of month
                  </span>
                ) : null}
              </th>
              <td className={AMOUNT}>{formatMoney(m.committedIncome)}</td>
              <td className={AMOUNT}>{formatMoney(m.committedExpense)}</td>
              {projection ? (
                <>
                  <td className={cn(AMOUNT, 'text-muted-foreground italic')}>
                    {formatMoney(m.projectedIncome)}
                  </td>
                  <td className={cn(AMOUNT, 'text-muted-foreground italic')}>
                    {formatMoney(m.projectedExpense)}
                  </td>
                </>
              ) : null}
              <td
                className={cn(
                  AMOUNT,
                  'font-medium',
                  m.committedBalance.amountCents < 0 && 'text-destructive',
                )}
              >
                {formatMoney(m.committedBalance)}
              </td>
              {projection ? (
                <td
                  className={cn(
                    AMOUNT,
                    'font-medium italic',
                    m.balance.amountCents < 0 && 'text-destructive',
                  )}
                >
                  {formatMoney(m.balance)}
                </td>
              ) : null}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function MonthItems({
  month,
  lookups,
}: {
  month: ForecastMonth;
  lookups: ReturnType<typeof useLookups>;
}) {
  const label = monthYear(month.month);
  return (
    <details className="min-w-0 py-2">
      <summary className="cursor-pointer text-sm font-medium text-primary">
        {`${label} (${month.items.length})`}
      </summary>
      <ul aria-label={`Committed in ${label}`} className="mt-1 divide-y">
        {month.items.map((item, i) => {
          const category = lookups.category.get(item.categoryId)?.name;
          const amount = signedAmount(item);
          return (
            <li key={i} className="flex items-center gap-3 py-2 text-sm">
              <div className="min-w-0 flex-1">
                <p className="flex min-w-0 items-center gap-2 font-medium">
                  <span className="truncate" title={item.note || category}>
                    {item.note || category || '—'}
                  </span>
                  {item.ruleId ? <Badge>Recurring</Badge> : null}
                </p>
                <p className="text-xs text-muted-foreground [overflow-wrap:anywhere]">
                  {[
                    shortDate(item.date),
                    item.note ? category : undefined,
                    lookups.source.get(item.sourceId)?.name,
                  ]
                    .filter(Boolean)
                    .join(' · ')}
                </p>
              </div>
              <span
                className={cn(
                  'tabular font-medium whitespace-nowrap',
                  amount.className,
                )}
              >
                {amount.text}
              </span>
            </li>
          );
        })}
      </ul>
    </details>
  );
}

function CommittedItems({ months }: { months: ForecastMonth[] }) {
  const lookups = useLookups();
  const filled = months.filter((m) => m.items.length > 0);
  return (
    <Card>
      <CardHeader>
        <CardTitle>Committed items</CardTitle>
      </CardHeader>
      <CardContent>
        {filled.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            Nothing committed in these months: no active recurring items and no
            entries dated in the future.
          </p>
        ) : (
          <div className="grid min-w-0 divide-y">
            {filled.map((m) => (
              <MonthItems key={m.month} month={m} lookups={lookups} />
            ))}
          </div>
        )}
      </CardContent>
    </Card>
  );
}

export function ForecastPage() {
  const search = useSearch({ strict: false });
  const navigate = useNavigate();
  const months = normalizeMonths(search.months);
  const query = useForecast(months);
  const forecast = query.data;

  return (
    <div>
      <PageHeader
        title="Forecast"
        description="Where your balance is heading: what is already committed, and an estimate of the rest."
        actions={
          <div
            role="radiogroup"
            aria-label="Months ahead"
            className="inline-flex rounded-lg border bg-card p-0.5"
          >
            {MONTH_CHOICES.map((n) => (
              <button
                key={n}
                type="button"
                role="radio"
                aria-checked={months === n}
                onClick={() =>
                  navigate({ to: '/forecast', search: { months: n } })
                }
                className={cn(
                  'rounded-md px-3 py-1.5 text-sm font-medium',
                  months === n
                    ? 'bg-primary text-primary-foreground'
                    : 'text-muted-foreground hover:bg-muted',
                )}
              >
                {`${n} months`}
              </button>
            ))}
          </div>
        }
      />
      {query.isError ? (
        <RetryError
          message={errorMessage(query.error)}
          onRetry={() => void query.refetch()}
        />
      ) : !forecast ? (
        <p className="text-sm text-muted-foreground">Loading…</p>
      ) : (
        <div className="grid grid-cols-[minmax(0,1fr)] gap-4">
          <Balances forecast={forecast} />
          <Card>
            <CardHeader>
              <CardTitle>Balance at the end of each month</CardTitle>
            </CardHeader>
            <CardContent className="grid grid-cols-[minmax(0,1fr)] gap-4">
              <Suspense fallback={<div className="h-64" />}>
                <ForecastChart forecast={forecast} />
              </Suspense>
              <MonthsTable forecast={forecast} />
              <ProjectionNote forecast={forecast} />
            </CardContent>
          </Card>
          <CommittedItems months={forecast.months} />
        </div>
      )}
    </div>
  );
}
