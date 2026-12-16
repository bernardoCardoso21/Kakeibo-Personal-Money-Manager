import { describe, expect, it } from 'vitest';
import { incomeBarGeometry } from './incomeBarGeometry';

describe('incomeBarGeometry', () => {
  it('splits capacity into received and expected and fills spent', () => {
    const g = incomeBarGeometry({
      receivedCents: 150000,
      expectedCents: 50000,
      spentCents: 40000,
    });
    expect(g).toEqual({
      received: 75,
      expected: 25,
      spent: 20,
      capacityEnd: 100,
      overspent: false,
    });
  });

  it('rescales to spent when spending passes capacity', () => {
    const g = incomeBarGeometry({
      receivedCents: 100,
      expectedCents: 0,
      spentCents: 200,
    });
    expect(g).toEqual({
      received: 50,
      expected: 0,
      spent: 100,
      capacityEnd: 50,
      overspent: true,
    });
  });

  it('treats spending exactly the capacity as not overspent', () => {
    const g = incomeBarGeometry({
      receivedCents: 100,
      expectedCents: 100,
      spentCents: 200,
    });
    expect(g.spent).toBe(100);
    expect(g.overspent).toBe(false);
  });

  it('draws nothing for an empty month', () => {
    expect(
      incomeBarGeometry({ receivedCents: 0, expectedCents: 0, spentCents: 0 }),
    ).toEqual({
      received: 0,
      expected: 0,
      spent: 0,
      capacityEnd: 0,
      overspent: false,
    });
  });

  it('fills the whole bar when spending against no income', () => {
    const g = incomeBarGeometry({
      receivedCents: 0,
      expectedCents: 0,
      spentCents: 500,
    });
    expect(g.spent).toBe(100);
    expect(g.capacityEnd).toBe(0);
    expect(g.overspent).toBe(true);
  });

  it('keeps a non-zero segment visible at 1% at least', () => {
    const g = incomeBarGeometry({
      receivedCents: 1,
      expectedCents: 99999,
      spentCents: 1,
    });
    expect(g.received).toBe(1);
    expect(g.expected).toBe(99);
    expect(g.spent).toBe(1);
    expect(g.capacityEnd).toBe(100);
  });

  it('keeps both income segments visible when spending dwarfs income', () => {
    const g = incomeBarGeometry({
      receivedCents: 1,
      expectedCents: 1,
      spentCents: 10000,
    });
    expect(g.received).toBe(1);
    expect(g.expected).toBe(1);
    expect(g.capacityEnd).toBe(2);
    expect(g.spent).toBe(100);
    expect(g.overspent).toBe(true);
  });
});
