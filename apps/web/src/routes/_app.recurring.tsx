import { createFileRoute } from '@tanstack/react-router';
import { Placeholder } from '@/components/Placeholder';

export const Route = createFileRoute('/_app/recurring')({
  component: () => <Placeholder title="Recurring" phase={8} />,
});
