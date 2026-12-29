import type { Schemas } from '@kakeibo/api-client';
import { formatRate, useArchiveCategory, useCategories } from '@kakeibo/shared';
import { Archive, Pencil, Plus } from 'lucide-react';
import { useState } from 'react';
import { toast } from 'sonner';
import { errorMessage, FormError } from '@/components/form';
import { PageHeader } from '@/components/page';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { CategoryDialog } from './CategoryDialog';

type Category = Schemas['Category'];

function CategoryList({
  title,
  items,
  onEdit,
  onArchive,
}: {
  title: string;
  items: Category[];
  onEdit: (category: Category) => void;
  onArchive: (category: Category) => void;
}) {
  return (
    <Card>
      <CardHeader>
        <CardTitle>{title}</CardTitle>
      </CardHeader>
      <CardContent>
        <ul className="divide-y">
          {items.map((c) => (
            <li
              key={c.id}
              className={`flex items-center justify-between gap-3 py-2 ${c.archivedAt ? 'opacity-60' : ''}`}
            >
              <div className="flex min-w-0 items-center gap-3">
                <span
                  aria-hidden
                  className="size-3 shrink-0 rounded-full"
                  style={{ backgroundColor: c.color }}
                />
                <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1">
                  <span className="max-w-full truncate">{c.name}</span>
                  {c.isSystem ? (
                    <Badge className="whitespace-nowrap">System</Badge>
                  ) : null}
                  {c.archivedAt ? (
                    <Badge className="whitespace-nowrap">Archived</Badge>
                  ) : null}
                  {c.tax ? (
                    <Badge className="whitespace-nowrap">
                      {c.tax.rateBps
                        ? `Tax ${formatRate(c.tax.rateBps)}`
                        : 'Tax payments'}
                    </Badge>
                  ) : null}
                </div>
              </div>
              <div className="flex shrink-0">
                <Button
                  variant="ghost"
                  size="icon"
                  aria-label={`Edit ${c.name}`}
                  onClick={() => onEdit(c)}
                >
                  <Pencil />
                </Button>
                {!c.isSystem && !c.archivedAt ? (
                  <Button
                    variant="ghost"
                    size="icon"
                    aria-label={`Archive ${c.name}`}
                    onClick={() => onArchive(c)}
                  >
                    <Archive />
                  </Button>
                ) : null}
              </div>
            </li>
          ))}
        </ul>
      </CardContent>
    </Card>
  );
}

export function CategoriesPage() {
  const [showArchived, setShowArchived] = useState(false);
  const categories = useCategories({ includeArchived: showArchived });
  const archive = useArchiveCategory();
  const [editing, setEditing] = useState<Category | 'new' | null>(null);

  const items = categories.data ?? [];

  async function onArchive(category: Category) {
    try {
      await archive.mutateAsync(category.id);
      toast.success(`${category.name} archived`);
    } catch (error) {
      toast.error(errorMessage(error));
    }
  }

  return (
    <>
      <PageHeader
        title="Categories"
        description="Group expenses and incomes. System categories can be renamed but not archived."
        actions={
          <>
            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={showArchived}
                onChange={(e) => setShowArchived(e.target.checked)}
              />
              Show archived
            </label>
            <Button onClick={() => setEditing('new')}>
              <Plus /> Add category
            </Button>
          </>
        }
      />
      {categories.isError ? (
        <FormError message={errorMessage(categories.error)} />
      ) : null}
      <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
        <CategoryList
          title="Expense categories"
          items={items.filter((c) => c.kind === 'expense')}
          onEdit={setEditing}
          onArchive={onArchive}
        />
        <CategoryList
          title="Income categories"
          items={items.filter((c) => c.kind === 'income')}
          onEdit={setEditing}
          onArchive={onArchive}
        />
      </div>
      {editing ? (
        <CategoryDialog
          open
          onOpenChange={(open) => !open && setEditing(null)}
          category={editing === 'new' ? undefined : editing}
        />
      ) : null}
    </>
  );
}
