import { addMonths, currentMonth, todayLocal } from '@kakeibo/shared';
import { ChevronLeft, ChevronRight } from 'lucide-react';
import { useState } from 'react';
import { PageHeader } from '@/components/page';
import { Button } from '@/components/ui/button';
import { BudgetPanel } from './BudgetPanel';

function monthLabel(month: string): string {
  const [y = 0, m = 1] = month.split('-').map(Number);
  return new Date(Date.UTC(y, m - 1, 1)).toLocaleDateString('en-GB', {
    month: 'long',
    year: 'numeric',
    timeZone: 'UTC',
  });
}

export function BudgetsPage() {
  const today = todayLocal();
  const [month, setMonth] = useState(currentMonth());

  return (
    <>
      <PageHeader
        title="Budgets"
        description="Set a monthly budget. Weekly and daily amounts are derived from it."
        actions={
          <div className="flex items-center gap-1">
            <Button
              variant="outline"
              size="icon"
              aria-label="Previous month"
              onClick={() => setMonth(addMonths(month, -1))}
            >
              <ChevronLeft />
            </Button>
            <span
              className="min-w-36 text-center text-sm font-medium"
              aria-live="polite"
            >
              {monthLabel(month)}
            </span>
            <Button
              variant="outline"
              size="icon"
              aria-label="Next month"
              onClick={() => setMonth(addMonths(month, 1))}
            >
              <ChevronRight />
            </Button>
          </div>
        }
      />
      <BudgetPanel month={month} today={today} />
    </>
  );
}
