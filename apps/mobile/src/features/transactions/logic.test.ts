import { formatMoney } from '@kakeibo/shared';
import { transaction } from '@/test/fixtures';
import { groupByDay, restoreRequest, signedAmount } from './logic';

describe('groupByDay', () => {
  it('groups transactions into day sections in list order with headings', () => {
    const items = [
      transaction('a', { date: '2026-12-16' }),
      transaction('b', { date: '2026-12-16' }),
      transaction('c', { date: '2026-12-15' }),
      transaction('d', { date: '2026-12-01' }),
    ];
    expect(
      groupByDay(items, '2026-12-16').map((s) => [
        s.title,
        s.data.map((t) => t.id),
      ]),
    ).toEqual([
      ['Today', ['a', 'b']],
      ['Yesterday', ['c']],
      ['Tuesday, 1 December', ['d']],
    ]);
  });

  it('returns no sections for no transactions', () => {
    expect(groupByDay([], '2026-12-16')).toEqual([]);
  });
});

describe('signedAmount', () => {
  const amount = { amountCents: 1250, currency: 'EUR' as const };
  it.each([
    [{ type: 'expense' as const, amount }, formatMoney(-1250)],
    [{ type: 'income' as const, amount }, `+${formatMoney(1250)}`],
    [{ type: 'transfer' as const, amount }, formatMoney(1250)],
    [
      { type: 'adjustment' as const, amount, direction: 'decrease' as const },
      formatMoney(-1250),
    ],
    [
      { type: 'adjustment' as const, amount, direction: 'increase' as const },
      `+${formatMoney(1250)}`,
    ],
  ])('%j is shown as %s', (tx, text) => {
    expect(signedAmount(tx)).toBe(text);
  });
});

describe('restoreRequest', () => {
  it('re-creates an expense with its fields', () => {
    const tx = transaction('a', { note: 'lunch' });
    expect(restoreRequest(tx)).toEqual({
      kind: 'transaction',
      body: {
        type: 'expense',
        amount: tx.amount,
        date: tx.date,
        sourceId: tx.sourceId,
        categoryId: tx.categoryId,
        note: 'lunch',
      },
    });
  });

  it('keeps addsToBudget only for extra incomes', () => {
    const extra = transaction('a', {
      type: 'income',
      incomeKind: 'extra',
      addsToBudget: false,
    });
    const main = transaction('b', {
      type: 'income',
      incomeKind: 'regular',
      addsToBudget: true,
    });
    expect(restoreRequest(extra)).toMatchObject({
      body: { incomeKind: 'extra', addsToBudget: false },
    });
    const mainBody = restoreRequest(main);
    expect(mainBody).toMatchObject({ body: { incomeKind: 'regular' } });
    expect(mainBody?.body).not.toHaveProperty('addsToBudget');
  });

  it('re-creates a transfer through /transfers', () => {
    const tx = transaction('a', {
      type: 'transfer',
      categoryId: undefined,
      toSourceId: 's2',
    });
    expect(restoreRequest(tx)).toEqual({
      kind: 'transfer',
      body: {
        fromSourceId: 's1',
        toSourceId: 's2',
        amount: tx.amount,
        date: tx.date,
      },
    });
  });

  it('cannot re-create an adjustment', () => {
    expect(
      restoreRequest(
        transaction('a', {
          type: 'adjustment',
          categoryId: undefined,
          direction: 'increase',
        }),
      ),
    ).toBeNull();
  });
});
