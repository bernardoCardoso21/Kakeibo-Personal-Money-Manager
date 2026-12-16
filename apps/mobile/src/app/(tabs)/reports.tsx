import { ReportsScreen } from '@/features/reports/ReportsScreen';
import { useToday } from '@/lib/useToday';

export default function ReportsTab() {
  const today = useToday();
  return <ReportsScreen today={today} />;
}
