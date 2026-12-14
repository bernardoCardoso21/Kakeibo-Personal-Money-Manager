import { EmptyState, PageHeader } from './page';

export function Placeholder({
  title,
  phase,
}: {
  title: string;
  phase: number;
}) {
  return (
    <>
      <PageHeader title={title} />
      <EmptyState title="Coming soon">
        This screen is built in phase {phase}.
      </EmptyState>
    </>
  );
}
