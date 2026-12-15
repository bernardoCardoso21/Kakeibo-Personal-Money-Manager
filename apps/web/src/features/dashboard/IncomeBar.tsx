import type { Schemas } from '@kakeibo/api-client';
import { formatMoney, periodLabel } from '@kakeibo/shared';
import { AlertTriangle, CircleCheck, OctagonAlert } from 'lucide-react';
import { useState } from 'react';
import { cn } from '@/lib/utils';
import { incomeBarGeometry } from './incomeBarGeometry';

type Status = Schemas['BudgetStatus'];

export const statusText: Record<Status, string> = {
  ok: 'On track',
  warning: 'Near the limit',
  over: 'Over income',
};

export const statusFill: Record<Status, string> = {
  ok: 'bg-status-good',
  warning: 'bg-status-warning',
  over: 'bg-status-critical',
};

const statusInk: Record<Status, string> = {
  ok: 'text-success',
  warning: 'text-warning',
  over: 'text-destructive',
};

const statusIcon = {
  ok: CircleCheck,
  warning: AlertTriangle,
  over: OctagonAlert,
} satisfies Record<Status, unknown>;

export function StatusLabel({
  status,
  text = statusText[status],
  testId,
}: {
  status: Status;
  text?: string;
  testId?: string;
}) {
  const Icon = statusIcon[status];
  return (
    <span
      data-testid={testId}
      className={cn(
        'inline-flex items-center gap-1 text-sm font-medium',
        statusInk[status],
      )}
    >
      <Icon aria-hidden className="size-4" />
      {text}
    </span>
  );
}

type Segment = 'received' | 'expected' | 'spent';

export function IncomeBar({ bar }: { bar: Schemas['IncomeBar'] }) {
  const [hover, setHover] = useState<Segment | null>(null);
  const g = incomeBarGeometry({
    receivedCents: bar.received.amountCents,
    expectedCents: bar.expected.amountCents,
    spentCents: bar.spent.amountCents,
  });
  const remainingCents = bar.remaining.amountCents;
  const remainingText =
    remainingCents < 0
      ? `${formatMoney(-remainingCents)} over`
      : `${formatMoney(remainingCents)} left`;
  const percent = Math.round(bar.percent);
  const hasExpected = bar.expected.amountCents > 0;

  const summary =
    `Income bar for ${periodLabel('month', bar.month)}: spent ${formatMoney(bar.spent)} ` +
    `of ${formatMoney(bar.capacity)} income (${percent}%). ` +
    `Received ${formatMoney(bar.received)}, expected ${formatMoney(bar.expected)}. ` +
    `${remainingText}. ${statusText[bar.status]}.`;

  const tooltip: Record<Segment, string> = {
    received: `Received ${formatMoney(bar.received)}`,
    expected: `Expected ${formatMoney(bar.expected)}`,
    spent: `Spent ${formatMoney(bar.spent)} (${percent}%)`,
  };
  const hoverProps = (segment: Segment) => ({
    onMouseEnter: () => setHover(segment),
    onMouseLeave: () => setHover(null),
  });

  return (
    <div
      data-testid="income-bar"
      data-status={bar.status}
      className="grid gap-3"
    >
      <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
        <p className="text-sm text-muted-foreground">
          Spent{' '}
          <strong
            data-testid="income-spent"
            className="text-3xl font-semibold text-foreground"
          >
            {formatMoney(bar.spent)}
          </strong>{' '}
          of{' '}
          <span
            data-testid="income-capacity"
            className="font-medium text-foreground"
          >
            {formatMoney(bar.capacity)}
          </span>{' '}
          income
        </p>
        <p
          data-testid="income-remaining"
          className={cn(
            'text-sm font-medium',
            remainingCents < 0 ? 'text-destructive' : 'text-foreground',
          )}
        >
          {remainingText}
        </p>
      </div>

      <div className="relative">
        <div
          role="img"
          aria-label={summary}
          className="relative h-7 w-full overflow-hidden rounded-md bg-chart-track"
        >
          {g.received > 0 ? (
            <div
              {...hoverProps('received')}
              className="absolute inset-y-0 left-0 rounded-l-md bg-chart-income"
              style={{ width: `${g.received}%` }}
            />
          ) : null}
          {g.expected > 0 ? (
            <div
              {...hoverProps('expected')}
              className="bg-hatch absolute inset-y-0 border-l-2 border-card"
              style={{ left: `${g.received}%`, width: `${g.expected}%` }}
            />
          ) : null}
          {g.spent > 0 ? (
            <div
              {...hoverProps('spent')}
              className={cn(
                'absolute top-1/2 left-0 h-3 -translate-y-1/2 rounded-r-sm shadow-[0_0_0_2px_var(--card)] transition-[width] duration-500',
                statusFill[bar.status],
              )}
              style={{ width: `${g.spent}%` }}
            />
          ) : null}
          {g.overspent && g.capacityEnd > 0 ? (
            <div
              className="absolute inset-y-0 w-0.5 bg-foreground"
              style={{ left: `calc(${g.capacityEnd}% - 1px)` }}
            />
          ) : null}
        </div>
        {hover ? (
          <div
            aria-hidden
            className="pointer-events-none absolute -top-9 left-1/2 -translate-x-1/2 rounded-md border bg-card px-2 py-1 text-xs whitespace-nowrap shadow-sm"
          >
            {tooltip[hover]}
          </div>
        ) : null}
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3">
        <ul
          aria-label="Legend"
          className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground"
        >
          <li className="flex items-center gap-1.5">
            <span aria-hidden className="size-3 rounded-sm bg-chart-income" />
            <span>Received</span>
            <span className="font-medium text-foreground">
              {formatMoney(bar.received)}
            </span>
          </li>
          {hasExpected ? (
            <li className="flex items-center gap-1.5">
              <span
                aria-hidden
                className="bg-hatch size-3 rounded-sm border border-chart-income"
              />
              <span>Expected</span>
              <span className="font-medium text-foreground">
                {formatMoney(bar.expected)}
              </span>
            </li>
          ) : null}
          <li className="flex items-center gap-1.5">
            <span
              aria-hidden
              className={cn('h-1.5 w-3 rounded-sm', statusFill[bar.status])}
            />
            <span>Spent</span>
            <span className="font-medium text-foreground">{percent}%</span>
          </li>
        </ul>
        <StatusLabel status={bar.status} testId="income-status" />
      </div>
    </div>
  );
}
