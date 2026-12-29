import { expect, test } from '@playwright/test';
import { E2E_EMAIL, E2E_PASSWORD } from '../playwright.config';

const eur = (amountCents: number) => ({ amountCents, currency: 'EUR' });

test('the income trend fits a phone with a very long category name', async ({
  page,
}) => {
  const LONG = 'W'.repeat(60);
  const months = Array.from(
    { length: 12 },
    (_, i) => `2026-${String(i + 1).padStart(2, '0')}`,
  );
  await page.route('**/summary/income-trend*', (route) =>
    route.fulfill({
      json: {
        start: '2026-01',
        end: '2026-12',
        months,
        streams: Array.from({ length: 10 }, (_, i) => ({
          categoryId: `00000000-0000-4000-8000-0000000000${10 + i}`,
          name: i === 0 ? LONG : `Stream ${i}`,
          color: '#111111',
          icon: 'store',
          total: eur(1200000 - i),
          byMonth: months.map(() => eur(100000)),
          average: eur(100000),
          changePercent: 0,
        })),
      },
    }),
  );
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto('/');
  await page.getByLabel('Email').fill(E2E_EMAIL);
  await page.getByLabel('Password').fill(E2E_PASSWORD);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible();
  await page.goto('/reports?period=month&key=2026-12');
  await expect(
    page.getByRole('list', { name: 'Chart legend' }).last(),
  ).toContainText(LONG);
  await page.getByText('Show months as table').click();

  const overflow = () =>
    page.evaluate(
      () => document.documentElement.scrollWidth - window.innerWidth,
    );
  expect(await overflow()).toBeLessThanOrEqual(0);

  await page
    .locator('.recharts-surface')
    .last()
    .hover({ position: { x: 150, y: 100 } });
  const row = page.locator('.recharts-tooltip-wrapper li', { hasText: LONG });
  await expect(row).toBeVisible();
  expect(
    await row.evaluate((li) => li.scrollWidth - li.clientWidth),
  ).toBeLessThanOrEqual(0);
  expect(
    await row.evaluate((li) => {
      const box = li.closest('.recharts-tooltip-wrapper');
      return (
        li.getBoundingClientRect().right -
        (box?.getBoundingClientRect().right ?? 0)
      );
    }),
  ).toBeLessThanOrEqual(0);
});
