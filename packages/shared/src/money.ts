import type { Schemas } from '@kakeibo/api-client';

export type Money = Schemas['Money'];

const MAX_DIGITS = 13;

const eur = new Intl.NumberFormat('pt-PT', {
  style: 'currency',
  currency: 'EUR',
});
const eurWhole = new Intl.NumberFormat('pt-PT', {
  style: 'currency',
  currency: 'EUR',
  minimumFractionDigits: 0,
  maximumFractionDigits: 0,
});

export function money(amountCents: number): Money {
  if (!Number.isSafeInteger(amountCents)) {
    throw new Error(`amountCents must be an integer, got ${amountCents}`);
  }
  return { amountCents, currency: 'EUR' };
}

export function formatMoney(
  value: Money | number,
  options: { compact?: boolean } = {},
): string {
  const cents = typeof value === 'number' ? value : value.amountCents;
  if (options.compact && cents % 100 === 0) return eurWhole.format(cents / 100);
  return eur.format(cents / 100);
}

export function formatRate(bps: number): string {
  const fraction = String(bps % 100)
    .padStart(2, '0')
    .replace(/0+$/, '');
  return `${Math.trunc(bps / 100)}${fraction && `,${fraction}`}%`;
}

function parseUnsigned(raw: string): number | null {
  const text = raw.replace(/[€\s\u00a0\u202f]/g, '');
  let integer: string;
  let fraction = '';
  if (/^\d+(?:[.,]\d{1,2})?$/.test(text)) {
    [integer = '', fraction = ''] = text.split(/[.,]/);
  } else if (/^\d{1,3}(?:\.\d{3})+,\d{1,2}$/.test(text)) {
    const [whole = '', frac = ''] = text.split(',');
    integer = whole.replace(/\./g, '');
    fraction = frac;
  } else {
    return null;
  }
  if (integer.length > MAX_DIGITS) return null;
  return Number(integer) * 100 + Number(fraction.padEnd(2, '0'));
}

export function parseAmountToCents(input: string): number | null {
  return parseUnsigned(input);
}

export function parseSignedAmountToCents(input: string): number | null {
  const trimmed = input.trim();
  if (trimmed.startsWith('-')) {
    const cents = parseUnsigned(trimmed.slice(1));
    return cents === null ? null : -cents;
  }
  return parseUnsigned(trimmed);
}

export function centsToInput(cents: number): string {
  const abs = Math.abs(cents);
  const fraction = String(abs % 100).padStart(2, '0');
  return `${cents < 0 ? '-' : ''}${Math.trunc(abs / 100)},${fraction}`;
}
