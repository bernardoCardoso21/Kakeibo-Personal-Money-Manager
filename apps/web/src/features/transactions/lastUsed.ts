type EntryType = 'expense' | 'income';

interface LastUsed {
  sourceId?: string;
  categoryId?: string;
}

const key = (type: EntryType) => `kakeibo-last-${type}`;

export function readLastUsed(type: EntryType): LastUsed {
  try {
    const value: unknown = JSON.parse(localStorage.getItem(key(type)) ?? '{}');
    return typeof value === 'object' && value !== null ? value : {};
  } catch {
    return {};
  }
}

export function writeLastUsed(type: EntryType, value: Required<LastUsed>) {
  localStorage.setItem(key(type), JSON.stringify(value));
}
