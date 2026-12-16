import { fireEvent, screen } from '@testing-library/react-native';
import { category, eur, source, transaction } from '@/test/fixtures';
import { renderWithApi } from '@/test/render';
import { NewTransaction, TransactionEditor } from './TransactionEditor';

const today = '2026-12-16';

const routes = () => ({
  'GET /categories': () => ({
    items: [
      category('food', 'Food', 1),
      category('salary', 'Salary', 2, { kind: 'income' }),
    ],
  }),
  'GET /sources': () => ({
    items: [source('s1', 'Bank 1'), source('s2', 'Cash')],
  }),
  'GET /transactions': () => ({ items: [] }),
});

describe('TransactionEditor', () => {
  it('opens the expense keypad form for an expense', async () => {
    await renderWithApi(
      <TransactionEditor
        today={today}
        transaction={transaction('t1', { amount: eur(1250) })}
        onSaved={jest.fn()}
      />,
      routes(),
    );
    expect(
      await screen.findByRole('button', { name: 'Save expense' }),
    ).toBeOnTheScreen();
  });

  it('opens the income form for an income', async () => {
    await renderWithApi(
      <TransactionEditor
        today={today}
        transaction={transaction('t2', {
          type: 'income',
          categoryId: 'salary',
          incomeKind: 'regular',
        })}
        onSaved={jest.fn()}
      />,
      routes(),
    );
    expect(
      await screen.findByRole('button', { name: 'Save income' }),
    ).toBeOnTheScreen();
  });

  it('opens the transfer form for a transfer', async () => {
    await renderWithApi(
      <TransactionEditor
        today={today}
        transaction={transaction('t3', {
          type: 'transfer',
          toSourceId: 's2',
          categoryId: undefined,
        })}
        onSaved={jest.fn()}
      />,
      routes(),
    );
    expect(
      await screen.findByRole('button', { name: 'Save transfer' }),
    ).toBeOnTheScreen();
  });

  it('explains that adjustments are edited by reconciling the source', async () => {
    await renderWithApi(
      <TransactionEditor
        today={today}
        transaction={transaction('t4', { type: 'adjustment' })}
        onSaved={jest.fn()}
      />,
      routes(),
    );
    expect(
      await screen.findByText(
        'Adjustments are created by reconciling a source.',
      ),
    ).toBeOnTheScreen();
  });
});

describe('NewTransaction', () => {
  it('starts on expense and switches to income', async () => {
    await renderWithApi(
      <NewTransaction today={today} onSaved={jest.fn()} />,
      routes(),
    );
    expect(
      await screen.findByRole('button', { name: 'Save expense' }),
    ).toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('tab', { name: 'Income' }));
    expect(
      await screen.findByRole('button', { name: 'Save income' }),
    ).toBeOnTheScreen();
    await fireEvent.press(screen.getByRole('tab', { name: 'Expense' }));
    expect(
      await screen.findByRole('button', { name: 'Save expense' }),
    ).toBeOnTheScreen();
  });
});
