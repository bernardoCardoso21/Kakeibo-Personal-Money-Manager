import type { Schemas } from '@kakeibo/api-client';
import { formatMoney, formatRate, useTaxReserve } from '@kakeibo/shared';
import { useState, type ReactNode } from 'react';
import { errorMessage } from '@/components/form';
import { RetryError } from '@/features/imports/RetryError';
import { dayMonthYear } from '@/lib/amounts';

function Line({
  title,
  detail,
  amount,
}: {
  title: ReactNode;
  detail?: string;
  amount: string;
}) {
  return (
    <li className="flex items-baseline justify-between gap-3 py-1.5">
      <span className="min-w-0">
        <span className="block [overflow-wrap:anywhere]">{title}</span>
        {detail ? (
          <span className="block text-muted-foreground">{detail}</span>
        ) : null}
      </span>
      <span className="tabular shrink-0">{amount}</span>
    </li>
  );
}

function Lines({ tax }: { tax: Schemas['TaxReserve'] }) {
  return (
    <>
      <ul aria-label="Tax reserve" className="divide-y">
        {tax.categories.map((c) => (
          <Line
            key={c.categoryId}
            title={c.name}
            detail={`${formatMoney(c.income)} × ${formatRate(c.rateBps)} since ${dayMonthYear(c.from)}`}
            amount={formatMoney(c.setAside)}
          />
        ))}
        <Line
          title="Tax payments"
          // 0 - x, because -0 would be shown as "-0,00 €".
          amount={formatMoney(0 - tax.payments.amountCents)}
        />
        <Line
          title={<strong>Reserved</strong>}
          amount={formatMoney(tax.reserve)}
        />
      </ul>
      {tax.payments.amountCents > tax.setAside.amountCents ? (
        <p>
          You have paid more tax than you set aside, so nothing is reserved.
        </p>
      ) : null}
      <p className="text-muted-foreground">
        An estimate from the rates you set, not tax advice.
      </p>
    </>
  );
}

export function TaxBreakdown() {
  const [open, setOpen] = useState(false);
  const query = useTaxReserve({ enabled: open });
  return (
    <details
      className="text-xs"
      onToggle={(e) => setOpen(e.currentTarget.open)}
    >
      <summary className="cursor-pointer py-1 font-medium text-primary">
        How the reserve is worked out
      </summary>
      <div className="grid gap-2 pt-1">
        {query.isError ? (
          <RetryError
            message={errorMessage(query.error)}
            onRetry={() => void query.refetch()}
          />
        ) : query.data ? (
          <Lines tax={query.data} />
        ) : (
          <p className="text-muted-foreground">Loading…</p>
        )}
      </div>
    </details>
  );
}
