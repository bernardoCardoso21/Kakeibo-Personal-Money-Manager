export interface IncomeBarGeometry {
  received: number;
  expected: number;
  spent: number;
  capacityEnd: number;
  overspent: boolean;
}

const MIN_VISIBLE = 1;

// All values are percentages of the bar's width. The bar spans the capacity, or the spending once it passes it.
export function incomeBarGeometry({
  receivedCents,
  expectedCents,
  spentCents,
}: {
  receivedCents: number;
  expectedCents: number;
  spentCents: number;
}): IncomeBarGeometry {
  const capacity = receivedCents + expectedCents;
  const scale = Math.max(capacity, spentCents);
  if (scale <= 0) {
    return {
      received: 0,
      expected: 0,
      spent: 0,
      capacityEnd: 0,
      overspent: false,
    };
  }
  const pct = (cents: number) =>
    cents > 0 ? Math.max(MIN_VISIBLE, (cents / scale) * 100) : 0;

  const capacityEnd =
    receivedCents > 0 && expectedCents > 0
      ? Math.max(2 * MIN_VISIBLE, pct(capacity))
      : pct(capacity);
  let received = expectedCents > 0 ? pct(receivedCents) : capacityEnd;
  let expected = capacityEnd - received;
  if (expectedCents > 0 && expected < MIN_VISIBLE) {
    expected = Math.min(MIN_VISIBLE, capacityEnd);
    received = capacityEnd - expected;
  }
  return {
    received,
    expected,
    spent: pct(spentCents),
    capacityEnd,
    overspent: spentCents > capacity,
  };
}
