import type { Schemas } from '@kakeibo/api-client';
import {
  formatMoney,
  periodLabel,
  useDashboard,
  useTransactions,
} from '@kakeibo/shared';
import { Link } from '@tanstack/react-router';
import { Plus } from 'lucide-react';
import type { ReactNode } from 'react';
import { errorMessage, FormError } from '@/components/form';
import { Meter } from '@/components/Meter';
import { PageHeader } from '@/components/page';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { useQuickAdd } from '@/features/transactions/QuickAdd';
import { shortDate, signedAmount } from '@/lib/amounts';
import { useLookups } from '@/lib/lookups';
import { cn } from '@/lib/utils';
import { IncomeBar, StatusLabel } from './IncomeBar';
import { TaxBreakdown } from './TaxBreakdown';

function Tile({
  label,
  testId,
  value,
  hint,
}: {
  label: string;
  testId: string;
  value: ReactNode;
  hint?: ReactNode;
}) {
  return (
    <Card>
      <CardContent className="grid gap-1">
        <p className="text-sm text-muted-foreground">{label}</p>
        <p data-testid={testId} className="text-2xl font-semibold">
          {value}
        </p>
        {hint ? <p className="text-xs text-muted-foreground">{hint}</p> : null}
      </CardContent>
    </Card>
  );
}

function Row({
  dot,
  title,
  detail,
  amount,
}: {
  dot?: string;
  title: string;
  detail: string;
  amount: { text: string; className: string };
}) {
  return (
    <li className="flex items-center gap-3 py-2.5">
      <span
        aria-hidden
        className="size-2.5 shrink-0 rounded-full bg-muted-foreground/40"
        style={dot ? { backgroundColor: dot } : undefined}
      />
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm font-medium">{title}</span>
        <span className="block truncate text-xs text-muted-foreground">
          {detail}
        </span>
      </span>
      <span
        className={cn('tabular shrink-0 text-sm font-medium', amount.className)}
      >
        {amount.text}
      </span>
    </li>
  );
}

function MonthBudget({ budget }: { budget: Schemas['MonthBudgetStatus'] }) {
  const unset = budget.effective.amountCents === 0;
  return (
    <Card data-testid="month-budget">
      <CardHeader>
        <CardTitle>Month budget</CardTitle>
      </CardHeader>
      <CardContent className="grid gap-3">
        {unset ? (
          <p className="text-sm">
            No budget set.{' '}
            <Link to="/budgets" className="font-medium text-primary underline">
              Set one
            </Link>
          </p>
        ) : (
          <>
            <p className="text-sm text-muted-foreground">
              <span className="text-xl font-semibold text-foreground">
                {formatMoney(budget.spent)}
              </span>{' '}
              of {formatMoney(budget.effective)}
            </p>
            <Meter
              percent={budget.percent}
              status={budget.status}
              label="Month budget used"
            />
            <div className="flex items-center justify-between gap-2 text-sm">
              <span
                className={cn(
                  budget.remaining.amountCents < 0 && 'text-destructive',
                )}
              >
                {budget.remaining.amountCents < 0
                  ? `${formatMoney(-budget.remaining.amountCents)} over`
                  : `${formatMoney(budget.remaining)} left`}
              </span>
              <StatusLabel status={budget.status} />
            </div>
          </>
        )}
      </CardContent>
    </Card>
  );
}

function Upcoming({ items }: { items: Schemas['UpcomingOccurrence'][] }) {
  const lookups = useLookups();
  return (
    <Card>
      <CardHeader>
        <CardTitle id="upcoming-title">Upcoming (next 7 days)</CardTitle>
      </CardHeader>
      <CardContent className="pt-2">
        {items.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            Nothing due in the next 7 days.
          </p>
        ) : (
          <ul aria-labelledby="upcoming-title" className="divide-y">
            {items.map((o) => {
              const category = lookups.category.get(o.categoryId);
              const source = lookups.source.get(o.sourceId);
              return (
                <Row
                  key={`${o.ruleId}-${o.date}`}
                  dot={category?.color}
                  title={o.note || category?.name || 'Recurring'}
                  detail={[
                    shortDate(o.date),
                    o.note ? category?.name : undefined,
                    source?.name,
                  ]
                    .filter(Boolean)
                    .join(' · ')}
                  amount={signedAmount(o)}
                />
              );
            })}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}

function Recent() {
  const lookups = useLookups();
  const list = useTransactions({ limit: 5 });
  const items = list.data?.pages[0]?.items.slice(0, 5) ?? [];
  return (
    <Card>
      <CardHeader className="flex-row items-center justify-between">
        <CardTitle id="recent-title">Recent transactions</CardTitle>
        <Link
          to="/transactions"
          className="-my-1 inline-flex min-h-8 items-center px-2 text-sm font-medium text-primary underline-offset-4 hover:underline"
        >
          View all
        </Link>
      </CardHeader>
      <CardContent className="pt-2">
        {list.isPending ? (
          <p className="text-sm text-muted-foreground">Loading…</p>
        ) : items.length === 0 ? (
          <p className="text-sm text-muted-foreground">No transactions yet.</p>
        ) : (
          <ul aria-labelledby="recent-title" className="divide-y">
            {items.map((tx) => {
              const category = tx.categoryId
                ? lookups.category.get(tx.categoryId)
                : undefined;
              const title =
                tx.note ||
                (tx.type === 'transfer'
                  ? 'Transfer'
                  : tx.type === 'adjustment'
                    ? 'Balance adjustment'
                    : (category?.name ?? 'Uncategorised'));
              return (
                <Row
                  key={tx.id}
                  dot={category?.color}
                  title={title}
                  detail={[
                    shortDate(tx.date),
                    tx.note ? category?.name : undefined,
                    lookups.source.get(tx.sourceId)?.name,
                  ]
                    .filter(Boolean)
                    .join(' · ')}
                  amount={signedAmount(tx)}
                />
              );
            })}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}

export function DashboardPage() {
  const dashboard = useDashboard();
  const d = dashboard.data;
  const quickAdd = useQuickAdd();

  return (
    <div>
      <PageHeader
        title="Dashboard"
        description={d ? periodLabel('day', d.today) : undefined}
        actions={
          <Button onClick={quickAdd.open} aria-keyshortcuts="N">
            <Plus /> Add transaction
          </Button>
        }
      />
      {dashboard.isError ? (
        <FormError message={errorMessage(dashboard.error)} />
      ) : !d ? (
        <p className="text-sm text-muted-foreground">Loading…</p>
      ) : (
        <div className="grid grid-cols-1 gap-4">
          <Card>
            <CardHeader>
              <CardTitle>Income this month</CardTitle>
            </CardHeader>
            <CardContent>
              <IncomeBar bar={d.incomeBar} />
            </CardContent>
          </Card>

          <div className="grid gap-4 sm:grid-cols-3">
            <Tile
              label="Safe to spend today"
              testId="safe-to-spend"
              value={formatMoney(d.safeToSpendToday)}
              hint="Budget left ÷ days left, minus today's spending"
            />
            <Tile
              label="Net worth"
              testId="net-worth"
              value={formatMoney(d.netWorth)}
              hint="All active sources"
            />
            <Card>
              <CardContent className="grid gap-1">
                <p className="text-sm text-muted-foreground">Free money</p>
                <p
                  data-testid="free-money"
                  className={cn(
                    'text-2xl font-semibold',
                    d.freeMoney.amountCents < 0 && 'text-destructive',
                  )}
                >
                  {formatMoney(d.freeMoney)}
                </p>
                <p className="text-xs text-muted-foreground">
                  <span data-testid="allocated">
                    {formatMoney(d.allocatedToGoals)}
                  </span>{' '}
                  allocated to goals
                  {d.freeMoney.amountCents < 0 && !d.taxReserve
                    ? ' · over-allocated'
                    : ''}
                </p>
                {d.taxReserve ? (
                  <>
                    <p className="text-xs text-muted-foreground">
                      <span data-testid="tax-reserve">
                        {formatMoney(d.taxReserve)}
                      </span>{' '}
                      reserved for tax
                      {d.freeMoney.amountCents < 0
                        ? ' · more than you have'
                        : ''}
                    </p>
                    <TaxBreakdown />
                  </>
                ) : null}
              </CardContent>
            </Card>
          </div>

          <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
            <MonthBudget budget={d.monthBudget} />
            <Upcoming items={d.upcomingRecurring} />
            <Recent />
          </div>
        </div>
      )}
    </div>
  );
}
