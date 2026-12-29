import { readFile } from 'node:fs/promises';
import { expect, test, type Page } from '@playwright/test';
import { E2E_EMAIL, E2E_PASSWORD } from '../playwright.config';

const eur = new Intl.NumberFormat('pt-PT', {
  style: 'currency',
  currency: 'EUR',
});
const fmt = (cents: number) => eur.format(cents / 100);

interface Money {
  amountCents: number;
}
interface Dashboard {
  incomeBar: {
    spent: Money;
    capacity: Money;
    remaining: Money;
    status: string;
  };
  safeToSpendToday: Money;
  netWorth: Money;
  freeMoney: Money;
  taxReserve?: Money;
  monthBudget: {
    effective: Money;
    spent: Money;
    remaining: Money;
    percent: number;
  };
}

interface Forecast {
  openingBalance: Money;
  months: { committedExpense: Money; committedBalance: Money }[];
}

function lisbonToday() {
  const [y, m, d] = new Intl.DateTimeFormat('en-CA', {
    timeZone: 'Europe/Lisbon',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  })
    .format(new Date())
    .split('-')
    .map(Number) as [number, number, number];
  return { y, m, d, daysInMonth: new Date(Date.UTC(y, m, 0)).getUTCDate() };
}

function isoToday() {
  const { y, m, d } = lisbonToday();
  return [y, m, d].map((n) => String(n).padStart(2, '0')).join('-');
}

async function openDashboard(page: Page): Promise<Dashboard> {
  const response = page.waitForResponse(
    (r) => new URL(r.url()).pathname === '/dashboard' && r.ok(),
  );
  await page.getByRole('link', { name: 'Dashboard' }).click();
  const dashboard = (await (await response).json()) as Dashboard;
  await expect(page.getByTestId('income-spent')).toBeVisible();
  return dashboard;
}

test('log in, add a source and an expense, set a budget, and read the same numbers everywhere', async ({
  page,
}) => {
  const SPENT = 4250;
  const OPENING = 100000;
  const BUDGET = 60000;

  await page.goto('/');
  await expect(page).toHaveURL(/\/login/);
  await page.getByLabel('Email').fill(E2E_EMAIL);
  await page.getByLabel('Password').fill(E2E_PASSWORD);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible();
  await expect(page.getByTestId('income-spent')).toHaveText(fmt(0));

  await page.getByRole('link', { name: 'Sources' }).click();
  await page.getByRole('button', { name: 'Add source' }).click();
  const sourceDialog = page.getByRole('dialog');
  await sourceDialog.getByLabel('Name').fill('E2E Bank');
  await sourceDialog.getByLabel('Opening balance').fill('1000');
  await sourceDialog.getByRole('button', { name: 'Save' }).click();
  await expect(page.getByLabel('E2E Bank balance')).toContainText(fmt(OPENING));

  await page.getByRole('link', { name: 'Transactions' }).click();
  await page.getByRole('button', { name: 'Add transaction' }).click();
  const drawer = page.getByRole('dialog');
  await drawer.getByLabel('Amount').fill('42,50');
  await drawer.getByLabel('Source').selectOption({ label: 'E2E Bank' });
  await drawer.getByLabel('Category').selectOption({ label: 'Food' });
  await drawer.getByLabel('Note').fill('Groceries');
  await drawer.getByRole('button', { name: 'Save' }).click();
  await expect(drawer).toBeHidden();
  await expect(page.getByText('Groceries')).toBeVisible();

  let d = await openDashboard(page);
  expect(d.incomeBar.spent.amountCents).toBe(SPENT);
  expect(d.netWorth.amountCents).toBe(OPENING - SPENT);
  await expect(page.getByTestId('income-spent')).toHaveText(fmt(SPENT));
  await expect(page.getByTestId('income-capacity')).toHaveText(
    fmt(d.incomeBar.capacity.amountCents),
  );
  await expect(page.getByTestId('income-bar')).toHaveAttribute(
    'data-status',
    d.incomeBar.status,
  );
  await expect(page.getByTestId('net-worth')).toHaveText(fmt(OPENING - SPENT));
  await expect(page.getByTestId('free-money')).toHaveText(
    fmt(d.freeMoney.amountCents),
  );
  await expect(page.getByTestId('month-budget')).toContainText('No budget set');

  await page.getByRole('link', { name: 'Budgets' }).click();
  await page.getByLabel('Monthly budget').fill('600');
  const put = page.waitForResponse(
    (r) => r.request().method() === 'PUT' && r.url().includes('/budgets/'),
  );
  await page.getByRole('button', { name: 'Save budget' }).click();
  expect((await put).ok()).toBe(true);

  d = await openDashboard(page);
  const { d: day, daysInMonth } = lisbonToday();
  const safe = Math.max(
    0,
    Math.floor(BUDGET / (daysInMonth - day + 1)) - SPENT,
  );
  expect(d.monthBudget.effective.amountCents).toBe(BUDGET);
  expect(d.monthBudget.remaining.amountCents).toBe(BUDGET - SPENT);
  expect(d.safeToSpendToday.amountCents).toBe(safe);
  const budget = page.getByTestId('month-budget');
  await expect(budget).toContainText(fmt(SPENT));
  await expect(budget).toContainText(fmt(BUDGET));
  await expect(budget).toContainText(`${fmt(BUDGET - SPENT)} left`);
  await expect(budget.getByRole('progressbar')).toHaveAttribute(
    'aria-valuenow',
    String(Math.round(d.monthBudget.percent)),
  );
  await expect(page.getByTestId('safe-to-spend')).toHaveText(fmt(safe));

  await page.getByRole('link', { name: 'Reports' }).click();
  await expect(page.getByTestId('total-expense')).toHaveText(fmt(SPENT));
  await expect(page.getByTestId('total-income')).toHaveText(fmt(0));
  await expect(page.getByTestId('total-net')).toHaveText(fmt(-SPENT));
  const periodBudget = page.getByTestId('period-budget');
  await expect(periodBudget).toContainText(fmt(BUDGET));
  await expect(periodBudget).toContainText(`${fmt(BUDGET - SPENT)} left`);
  const food = page
    .getByRole('table', { name: 'Spending by category' })
    .getByRole('row', { name: /Food/ });
  await expect(food).toContainText(fmt(SPENT));
  await expect(food).toContainText('100%');

  await page.getByRole('link', { name: 'Budgets' }).click();
  await page.getByRole('button', { name: 'New budget' }).click();
  const budgetDialog = page.getByRole('dialog', { name: 'New budget' });
  await budgetDialog.getByLabel('Name').fill('Groceries');
  await budgetDialog.getByLabel('Amount').fill('100');
  await budgetDialog.getByRole('checkbox', { name: 'Food' }).check();
  await budgetDialog.getByLabel('Repeats').selectOption({ label: 'Monthly' });
  await budgetDialog.getByRole('button', { name: 'Save' }).click();
  await expect(budgetDialog).toBeHidden();
  const groceries = page.getByRole('article', { name: 'Groceries' });
  await expect(groceries).toContainText(`${fmt(SPENT)} of ${fmt(10000)}`);

  await page.getByRole('link', { name: 'Transactions' }).click();
  await page.getByRole('button', { name: 'Add transaction' }).click();
  await drawer.getByLabel('Amount').fill('10,00');
  await drawer.getByLabel('Source').selectOption({ label: 'E2E Bank' });
  await drawer.getByLabel('Category').selectOption({ label: 'Food' });
  await drawer.getByLabel('Date').fill(isoToday());
  await drawer.getByRole('button', { name: 'Save' }).click();
  await expect(drawer).toBeHidden();

  await page.getByRole('link', { name: 'Budgets' }).click();
  await expect(groceries).toContainText(
    `${fmt(SPENT + 1000)} of ${fmt(10000)}`,
  );
  await expect(groceries.getByRole('progressbar')).toHaveAttribute(
    'aria-valuenow',
    '53',
  );

  const BEFORE_IMPORT = OPENING - SPENT - 1000;
  const IMPORTED = 150000 - 3420 - 1905;
  const csv = {
    name: 'e2e-bank.csv',
    mimeType: 'text/csv',
    buffer: Buffer.from(
      [
        'Data;Descritivo;Valor',
        `${isoToday()};Supermercado São João;-34,20`,
        `${isoToday()};Livraria;-19,05`,
        `${isoToday()};Ordenado;1.500,00`,
      ].join('\n'),
    ),
  };
  const past = page.getByRole('region', { name: 'Past imports' });

  await page.getByRole('link', { name: 'Transactions' }).click();
  await page.getByRole('link', { name: 'Import' }).click();
  await expect(past).toContainText('No imports yet.');
  await page.getByLabel('Choose CSV file').setInputFiles(csv);
  await expect(page.getByRole('heading', { name: '3. Review' })).toBeVisible();
  await page.getByRole('button', { name: 'Import 3 transactions' }).click();
  const done = page.getByRole('region', { name: '4. Done' });
  await expect(done).toContainText('3 transactions imported');
  await expect(done).toContainText(fmt(BEFORE_IMPORT + IMPORTED));

  await done.getByRole('button', { name: 'Import another file' }).click();
  await expect(past).toContainText('3 transactions');
  await page.getByLabel('Choose CSV file').setInputFiles(csv);
  await expect(page.getByText('0 new · 3 already imported')).toBeVisible();
  await expect(
    page.getByRole('button', { name: 'Import 0 transactions' }),
  ).toBeDisabled();

  await page.getByRole('link', { name: 'Sources' }).click();
  const balance = page.getByLabel('E2E Bank balance');
  await expect(balance).toContainText(fmt(BEFORE_IMPORT + IMPORTED));

  await page.getByRole('link', { name: 'Transactions' }).click();
  await expect(page.getByText('Supermercado São João')).toBeVisible();
  const downloading = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Export CSV' }).click();
  const download = await downloading;
  expect(download.suggestedFilename()).toBe('kakeibo-transactions.csv');
  const exported = await readFile(await download.path(), 'utf8');
  expect(exported).toContain('Supermercado São João');
  expect(exported).toContain('-34,20');
  expect(exported.trim().split('\n')).toHaveLength(1 + 2 + 3);

  await page.getByRole('link', { name: 'Reports' }).click();
  const stream = page
    .getByRole('table', { name: 'Income by stream' })
    .getByRole('row', { name: /Other income/ });
  await expect(stream).toContainText(fmt(150000));
  await expect(stream).toContainText('Nothing to compare');

  await page.getByRole('link', { name: 'Transactions' }).click();
  await page.getByRole('link', { name: 'Import' }).click();
  await past.getByRole('button', { name: /Undo import of e2e-bank/ }).click();
  const undo = page.getByRole('dialog', { name: 'Undo import?' });
  await undo.getByRole('button', { name: 'Undo import' }).click();
  await expect(undo).toBeHidden();
  await expect(past).toContainText('No imports yet.');

  await page.getByRole('link', { name: 'Sources' }).click();
  await expect(balance).toContainText(fmt(BEFORE_IMPORT));
  await page.getByRole('link', { name: 'Transactions' }).click();
  await expect(page.getByText('Groceries')).toBeVisible();
  await expect(page.getByText('Supermercado São João')).toHaveCount(0);

  await page.getByRole('link', { name: 'Recurring' }).click();
  await page.getByRole('button', { name: 'New recurring' }).click();
  const ruleDialog = page.getByRole('dialog');
  await ruleDialog.getByLabel('Amount').fill('300');
  await ruleDialog.getByLabel('Source').selectOption({ label: 'E2E Bank' });
  await ruleDialog.getByLabel('Category').selectOption({ label: 'Utilities' });
  await ruleDialog.getByLabel('Repeats').selectOption({ label: 'Monthly' });
  await ruleDialog.getByLabel('Day of month').fill('1');
  await ruleDialog.getByLabel('Start date').fill(isoToday());
  await ruleDialog.getByLabel('Note').fill('Rent');
  await ruleDialog.getByRole('button', { name: 'Save' }).click();
  await expect(ruleDialog).toBeHidden();

  const forecasting = page.waitForResponse(
    (r) => new URL(r.url()).pathname === '/forecast' && r.ok(),
  );
  await page.getByRole('link', { name: 'Forecast' }).click();
  const forecast = (await (await forecasting).json()) as Forecast;
  const next = forecast.months[1]!;
  expect(next.committedExpense.amountCents).toBe(30000);
  expect(next.committedBalance.amountCents).toBe(
    forecast.openingBalance.amountCents - 30000,
  );
  await expect(page.getByTestId('balance-today')).toHaveText(
    fmt(forecast.openingBalance.amountCents),
  );
  await expect(page.getByTestId('balance-committed')).toHaveText(
    fmt(forecast.months.at(-1)!.committedBalance.amountCents),
  );
  await expect(page.getByTestId('projection-note')).toContainText(
    'No projection yet',
  );
  const upcoming = page.getByRole('table', { name: 'Forecast by month' });
  await expect(upcoming.getByRole('row')).toHaveCount(2 + 7);
  await expect(upcoming.getByRole('row').nth(3)).toContainText(fmt(30000));
  await page
    .getByText(/\(1\)$/)
    .first()
    .click();
  await expect(page.getByText('Rent').first()).toBeVisible();

  await page.getByRole('radio', { name: '3 months' }).click();
  await expect(upcoming.getByRole('row')).toHaveCount(2 + 4);
  await expect(page).toHaveURL(/\/forecast\?months=3$/);
  await page.reload();
  await expect(upcoming.getByRole('row')).toHaveCount(2 + 4);

  d = await openDashboard(page);
  const FREE = d.freeMoney.amountCents;
  expect(d.taxReserve).toBeUndefined();
  await expect(page.getByTestId('tax-reserve')).toHaveCount(0);

  await page.getByRole('link', { name: 'Categories' }).click();
  await page.getByRole('button', { name: 'Edit Metafy' }).click();
  const category = page.getByRole('dialog', { name: 'Edit category' });
  await category.getByLabel('Set aside for tax').check();
  await category.getByLabel('Tax rate (%)').fill('25,5');
  await category.getByRole('button', { name: 'Save' }).click();
  await expect(category).toBeHidden();
  await expect(page.getByText('Tax 25,5%')).toBeVisible();
  await page.getByRole('button', { name: 'Add category' }).click();
  const newCategory = page.getByRole('dialog', { name: 'New category' });
  await newCategory.getByLabel('Name').fill('IRS');
  await newCategory.getByLabel('Counts as tax payments').check();
  await newCategory.getByRole('button', { name: 'Save' }).click();
  await expect(newCategory).toBeHidden();
  await expect(page.getByText('Tax payments')).toBeVisible();

  await page.getByRole('link', { name: 'Transactions' }).click();
  await page.getByRole('button', { name: 'Add transaction' }).click();
  await drawer.getByRole('tab', { name: 'Income' }).click();
  await drawer.getByLabel('Amount').fill('400,01');
  await drawer.getByLabel('Source').selectOption({ label: 'E2E Bank' });
  await drawer.getByLabel('Category').selectOption({ label: 'Metafy' });
  await drawer.getByLabel('Regular').check();
  await drawer.getByRole('button', { name: 'Save' }).click();
  await expect(drawer).toBeHidden();

  const SET_ASIDE = 10201;
  const EARNED = 40001;
  d = await openDashboard(page);
  expect(d.taxReserve?.amountCents).toBe(SET_ASIDE);
  expect(d.freeMoney.amountCents).toBe(FREE + EARNED - SET_ASIDE);
  await expect(page.getByTestId('tax-reserve')).toHaveText(fmt(SET_ASIDE));

  await page.getByRole('link', { name: 'Transactions' }).click();
  await page.getByRole('button', { name: 'Add transaction' }).click();
  await drawer.getByLabel('Amount').fill('60');
  await drawer.getByLabel('Source').selectOption({ label: 'E2E Bank' });
  await drawer.getByLabel('Category').selectOption({ label: 'IRS' });
  await drawer.getByRole('button', { name: 'Save' }).click();
  await expect(drawer).toBeHidden();

  d = await openDashboard(page);
  expect(d.taxReserve?.amountCents).toBe(SET_ASIDE - 6000);
  expect(d.freeMoney.amountCents).toBe(FREE + EARNED - SET_ASIDE);
  await expect(page.getByTestId('free-money')).toHaveText(
    fmt(FREE + EARNED - SET_ASIDE),
  );
  await page.getByText('How the reserve is worked out').click();
  const breakdown = page.getByRole('list', { name: 'Tax reserve' });
  await expect(breakdown).toContainText('× 25,5% since 1 Jan');
  await expect(breakdown.getByRole('listitem').last()).toContainText(
    fmt(SET_ASIDE - 6000),
  );
});
