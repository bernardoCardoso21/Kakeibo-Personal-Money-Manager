import type { Schemas } from '@kakeibo/api-client';
import { addDays, money, parseAmountToCents } from '@kakeibo/shared';

type Category = Schemas['Category'];
type Source = Schemas['Source'];
type Transaction = Schemas['Transaction'];

export type Digit = '0' | '1' | '2' | '3' | '4' | '5' | '6' | '7' | '8' | '9';
export type KeypadKey = Digit | ',' | 'back' | 'clear';

const MAX_INTEGER_DIGITS = 9;
const RECENT_DAYS = 90;

export function keypadReducer(text: string, key: KeypadKey): string {
  if (key === 'clear') return '';
  if (key === 'back') return text.slice(0, -1);
  const [integer = '', fraction] = text.split(',');
  if (key === ',') {
    if (fraction !== undefined) return text;
    return `${integer || '0'},`;
  }
  if (fraction !== undefined) {
    return fraction.length >= 2 ? text : text + key;
  }
  if (integer === '0') return key;
  if (integer.length >= MAX_INTEGER_DIGITS) return text;
  return text + key;
}

export function amountCents(text: string): number | null {
  const cents = parseAmountToCents(text.replace(/,$/, ''));
  return cents ? cents : null;
}

export function rankCategories(
  categories: Category[],
  recent: Transaction[],
): Category[] {
  const uses = new Map<string, number>();
  for (const t of recent) {
    if (t.type === 'expense' && t.categoryId) {
      uses.set(t.categoryId, (uses.get(t.categoryId) ?? 0) + 1);
    }
  }
  return categories
    .filter((c) => c.kind === 'expense' && !c.archivedAt)
    .sort(
      (a, b) =>
        (uses.get(b.id) ?? 0) - (uses.get(a.id) ?? 0) ||
        a.sortOrder - b.sortOrder ||
        a.name.localeCompare(b.name),
    );
}

export function defaultSourceId(
  sources: Source[],
  recent: Transaction[],
): string | null {
  const active = sources.filter((s) => !s.archivedAt);
  const activeIds = new Set(active.map((s) => s.id));
  const newest = recent
    .filter((t) => t.type === 'expense' && activeIds.has(t.sourceId))
    .sort(
      (a, b) =>
        b.date.localeCompare(a.date) || b.createdAt.localeCompare(a.createdAt),
    )[0];
  return newest?.sourceId ?? active[0]?.id ?? null;
}

export interface ExpenseDraft {
  amountText: string;
  categoryId: string | null;
  sourceId: string | null;
  date: string;
  note: string;
}

export function buildExpense(
  draft: ExpenseDraft,
): Schemas['TransactionCreate'] | null {
  const cents = amountCents(draft.amountText);
  if (!cents || !draft.categoryId || !draft.sourceId) return null;
  const note = draft.note.trim();
  return {
    type: 'expense',
    amount: money(cents),
    categoryId: draft.categoryId,
    sourceId: draft.sourceId,
    date: draft.date,
    ...(note ? { note } : {}),
  };
}

export function recentWindow(today: string): { from: string; to: string } {
  return { from: addDays(today, -(RECENT_DAYS - 1)), to: today };
}

type Dashboard = Schemas['Dashboard'];

const addCents = (m: Schemas['Money'], delta: number): Schemas['Money'] => ({
  ...m,
  amountCents: m.amountCents + delta,
});

export function applyExpenseToDashboard(
  dashboard: Dashboard,
  cents: number,
  date: string,
): Dashboard {
  if (date.slice(0, 7) !== dashboard.today.slice(0, 7)) return dashboard;
  const safe = dashboard.safeToSpendToday;
  return {
    ...dashboard,
    incomeBar: {
      ...dashboard.incomeBar,
      spent: addCents(dashboard.incomeBar.spent, cents),
      remaining: addCents(dashboard.incomeBar.remaining, -cents),
    },
    monthBudget: {
      ...dashboard.monthBudget,
      spent: addCents(dashboard.monthBudget.spent, cents),
      remaining: addCents(dashboard.monthBudget.remaining, -cents),
    },
    safeToSpendToday:
      date === dashboard.today
        ? { ...safe, amountCents: Math.max(0, safe.amountCents - cents) }
        : safe,
  };
}
