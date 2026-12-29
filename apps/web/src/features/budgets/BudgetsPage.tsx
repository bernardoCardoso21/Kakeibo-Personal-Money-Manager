import { addMonths, currentMonth, todayLocal } from '@kakeibo/shared';
import { ChevronLeft, ChevronRight, Plus } from 'lucide-react';
import { useState } from 'react';
import { PageHeader } from '@/components/page';
import { Button } from '@/components/ui/button';
import { BudgetPanel } from './BudgetPanel';
import { NamedBudgets } from './NamedBudgets';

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
  const [creating, setCreating] = useState(false);

  return (
    <>
      <PageHeader
        title="Budgets"
        description="Set an overall amount for each month, and named budgets for what you want to track."
        actions={
          <Button onClick={() => setCreating(true)}>
            <Plus /> New budget
          </Button>
        }
      />
      <section aria-labelledby="overall-heading" className="mb-8">
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
          <h2 id="overall-heading" className="text-lg font-semibold">
            Overall
          </h2>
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
        </div>
        <BudgetPanel month={month} today={today} />
      </section>
      <NamedBudgets creating={creating} onCreatingChange={setCreating} />
    </>
  );
}
