import { expect, test } from '@playwright/test';
import { E2E_EMAIL, E2E_PASSWORD } from '../playwright.config';

test('category badges stay whole on a phone, also with a very long name', async ({
  page,
}) => {
  const category = (id: number, name: string) => ({
    id: `00000000-0000-4000-8000-00000000000${id}`,
    name,
    kind: 'income',
    color: '#9333ea',
    icon: 'tag',
    isSystem: true,
    sortOrder: id,
    tax: { rateBps: 2000, from: '2026-01-01' },
  });
  await page.route('**/categories?*', (route) =>
    route.request().headers().accept?.includes('text/html')
      ? route.fallback()
      : route.fulfill({
          json: {
            items: [
              category(1, 'Pay'),
              category(2, 'Cardmarket sales'),
              category(3, 'W'.repeat(40)),
            ],
          },
        }),
  );
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto('/');
  await page.getByLabel('Email').fill(E2E_EMAIL);
  await page.getByLabel('Password').fill(E2E_PASSWORD);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page.getByRole('heading', { name: 'Dashboard' })).toBeVisible();
  await page.goto('/categories');
  const badges = page.getByText('Tax 20%');
  await expect(badges).toHaveCount(3);
  const heights = await badges.evaluateAll((els) =>
    els.map((el) => Math.round(el.getBoundingClientRect().height)),
  );
  expect(new Set(heights).size).toBe(1);
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth - window.innerWidth,
    ),
  ).toBeLessThanOrEqual(0);
});
