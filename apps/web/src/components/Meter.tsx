import type { Schemas } from '@kakeibo/api-client';
import { statusFill } from '@/features/dashboard/IncomeBar';
import { cn } from '@/lib/utils';

export function Meter({
  percent,
  status,
  label,
  className,
}: {
  percent: number;
  status?: Schemas['BudgetStatus'];
  label: string;
  className?: string;
}) {
  const value = Math.max(0, Math.round(percent));
  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={value}
      className={cn(
        'h-2 w-full overflow-hidden rounded-full bg-chart-track',
        className,
      )}
    >
      <div
        className={cn(
          'h-full rounded-full transition-[width] duration-500',
          status ? statusFill[status] : 'bg-chart-series',
        )}
        style={{ width: `${Math.min(value, 100)}%` }}
      />
    </div>
  );
}
