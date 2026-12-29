import { describe, expect, it } from 'vitest';
import {
  centsToInput,
  formatMoney,
  formatRate,
  money,
  parseAmountToCents,
} from './money';

const norm = (s: string) => s.replace(/\s/g, ' ');

describe('formatMoney', () => {
  it.each([
    [0, '0,00 €'],
    [5, '0,05 €'],
    [1250, '12,50 €'],
    [-1250, '-12,50 €'],
    [123456, '1234,56 €'],
    [12345678, '123 456,78 €'],
  ])('formats %d cents as %s', (cents, expected) => {
    expect(norm(formatMoney(cents))).toBe(expected);
  });

  it('accepts a wire Money object', () => {
    expect(norm(formatMoney({ amountCents: 95000, currency: 'EUR' }))).toBe(
      '950,00 €',
    );
  });

  it('can omit the fraction for whole euros', () => {
    expect(norm(formatMoney(150000, { compact: true }))).toBe('1500 €');
    expect(norm(formatMoney(150050, { compact: true }))).toBe('1500,50 €');
  });
});

describe('money', () => {
  it('builds the wire shape', () => {
    expect(money(1234)).toEqual({ amountCents: 1234, currency: 'EUR' });
  });

  it('rejects non-integer cents', () => {
    expect(() => money(12.5)).toThrow();
  });
});

describe('parseAmountToCents', () => {
  it.each([
    ['12', 1200],
    ['12,5', 1250],
    ['12,50', 1250],
    ['12.50', 1250],
    ['0,07', 7],
    ['1 234,56', 123456],
    ['1.234,56', 123456],
    ['  9,99 ', 999],
    ['€ 3', 300],
    ['3 €', 300],
  ])('parses %j as %d', (input, expected) => {
    expect(parseAmountToCents(input)).toBe(expected);
  });

  it.each([
    '',
    'abc',
    '1,234',
    '12,345',
    '1.2.3',
    '-5',
    '--1',
    '12,',
    ',5',
    '1e3',
  ])('rejects %j', (input) => {
    expect(parseAmountToCents(input)).toBeNull();
  });

  it('rejects amounts beyond the server bound of 10^15 cents', () => {
    expect(parseAmountToCents('9999999999999,99')).toBe(999999999999999);
    expect(parseAmountToCents('10000000000000')).toBeNull();
    expect(parseAmountToCents('123456789012345,67')).toBeNull();
  });

  it('does not lose precision through floats', () => {
    expect(parseAmountToCents('0,29')).toBe(29);
    expect(parseAmountToCents('1,15')).toBe(115);
  });
});

describe('centsToInput', () => {
  it.each([
    [1250, '12,50'],
    [5, '0,05'],
    [100000, '1000,00'],
    [0, '0,00'],
  ])('renders %d as %s', (cents, expected) => {
    expect(centsToInput(cents)).toBe(expected);
  });

  it('round-trips with parseAmountToCents', () => {
    for (const c of [1, 99, 100, 123456, 99999999]) {
      expect(parseAmountToCents(centsToInput(c))).toBe(c);
    }
  });
});

describe('formatRate', () => {
  it.each([
    [2500, '25%'],
    [1150, '11,5%'],
    [1125, '11,25%'],
    [1, '0,01%'],
    [10000, '100%'],
  ])('renders %d basis points as %s', (bps, expected) => {
    expect(formatRate(bps)).toBe(expected);
  });
});
