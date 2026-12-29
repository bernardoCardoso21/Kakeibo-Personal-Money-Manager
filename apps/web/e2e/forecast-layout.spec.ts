import { expect, test } from '@playwright/test';
import { E2E_EMAIL, E2E_PASSWORD } from '../playwright.config';

const eur = (amountCents: number) => ({ amountCents, currency: 'EUR' });

test('the forecast fits a phone with a very long note and large amounts', async ({
  page,
}) => {
  const LONG = 'W'.repeat(120);
  const BIG = 99999999999999;
  const id = '00000000-0000-4000-8000-000000000001';
  await page.route('**/forecast?*', (route) =>
    route.request().headers().accept?.includes('text/html')
      ? route.fallback()
      : route.fulfill({
          json: {
            today: '2026-12-14',
            openingBalance: eur(BIG),
            averagedMonths: 3,
            averageIncome: eur(BIG),
            averageExpense: eur(BIG),
            months: ['2026-12', '2027-01', '2027-02', '2027-03'].map(
              (month, i) => ({
                month,
                committedIncome: eur(BIG),
                committedExpense: eur(BIG),
                projectedIncome: eur(BIG),
                projectedExpense: eur(BIG),
                balance: eur(i % 2 ? -BIG : BIG),
                committedBalance: eur(BIG),
                items: [
                  {
                    date: `${month}-20`,
                    type: 'expense',
                    amount: eur(BIG),
                    sourceId: id,
                    categoryId: id,
                    ruleId: id,
                    note: LONG,
                  },
                ],
              }),
            ),
          },
        }),
  );
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto('/');
  await page.getByLabel('Email').fill(E2E_EMAIL);
  await page.getByLabel('Password').fill(E2E_PASSWORD);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible();
  await page.goto('/forecast');
  await page.getByText('Dec 2026 (1)').click();
  await expect(page.getByText(LONG).first()).toBeVisible();
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth - window.innerWidth,
    ),
  ).toBeLessThanOrEqual(0);
});
