import path from 'node:path';
import { expect, test, type Page } from '@playwright/test';

const out = (name: string) =>
  path.resolve(import.meta.dirname, '../../../docs/screenshots', name);

async function enterDemo(page: Page) {
  await page.goto('/login');
  await page.getByRole('button', { name: 'Try the demo' }).click();
  await expect(page.getByTestId('income-spent')).toBeVisible();
}

async function settled(page: Page) {
  await page.waitForLoadState('networkidle');
  await expect(page.getByText('Loading…')).toHaveCount(0);
  // Bars and charts animate in.
  await page.waitForTimeout(1500);
}

async function openPage(page: Page, name: string) {
  await page.getByRole('link', { name, exact: true }).click();
  await expect(page.getByRole('heading', { name, level: 1 })).toBeVisible();
  await settled(page);
}

test('screenshots', async ({ page }) => {
  await enterDemo(page);
  await settled(page);
  await page.screenshot({ path: out('dashboard.png') });
  for (const name of [
    'Transactions',
    'Reports',
    'Budgets',
    'Recurring',
    'Goals',
  ]) {
    await openPage(page, name);
    await page.screenshot({ path: out(`${name.toLowerCase()}.png`) });
  }
});

test('light theme screenshot', async ({ page }) => {
  await page.addInitScript(() =>
    localStorage.setItem('kakeibo-theme', 'light'),
  );
  await enterDemo(page);
  await settled(page);
  await page.screenshot({ path: out('dashboard-light.png') });
});

test.describe('phone', () => {
  test.use({ viewport: { width: 390, height: 844 } });

  test('phone screenshot', async ({ page }) => {
    await enterDemo(page);
    await settled(page);
    await page.screenshot({ path: out('dashboard-mobile.png') });
  });
});

test('tour', async ({ browser }, testInfo) => {
  const size = { width: 1280, height: 720 };
  const context = await browser.newContext({
    baseURL: testInfo.project.use.baseURL,
    timezoneId: 'Europe/Lisbon',
    viewport: size,
    recordVideo: { dir: testInfo.outputPath('video'), size },
  });
  const page = await context.newPage();
  const pause = (ms = 1500) => page.waitForTimeout(ms);
  const dashboard = async (action: () => Promise<unknown>) => {
    const response = page.waitForResponse(
      (r) => new URL(r.url()).pathname === '/dashboard' && r.ok(),
    );
    await action();
    return (await (await response).json()) as {
      safeToSpendToday: { amountCents: number };
    };
  };

  await page.goto('/login');
  await expect(
    page.getByRole('button', { name: 'Try the demo' }),
  ).toBeVisible();
  await pause();
  const before = await dashboard(() =>
    page.getByRole('button', { name: 'Try the demo' }).click(),
  );
  await expect(page.getByTestId('safe-to-spend')).toBeVisible();
  await pause(3000);

  await page.keyboard.press('n');
  const drawer = page.getByRole('dialog');
  await pause(1000);
  await drawer.getByLabel('Amount').pressSequentially('4,50', { delay: 150 });
  await drawer.getByLabel('Source').selectOption({ label: 'Main Bank' });
  await pause(500);
  await drawer.getByLabel('Category').selectOption({ label: 'Food' });
  await pause(500);
  await drawer.getByLabel('Note').pressSequentially('Coffee', { delay: 80 });
  await pause(1000);
  const after = await dashboard(() =>
    drawer.getByRole('button', { name: 'Save' }).click(),
  );
  await expect(drawer).toBeHidden();
  expect(after.safeToSpendToday.amountCents).toBeLessThan(
    before.safeToSpendToday.amountCents,
  );
  await pause(3000);

  await openPage(page, 'Transactions');
  await page.getByLabel('Category').selectOption({ label: 'Food' });
  await settled(page);
  await pause(1000);

  await openPage(page, 'Reports');
  const period = page.getByRole('radiogroup', { name: 'Period' });
  await period.getByRole('radio', { name: 'Week' }).click();
  await settled(page);
  await pause(500);
  await period.getByRole('radio', { name: 'Month' }).click();
  await settled(page);
  await pause(1000);

  await openPage(page, 'Goals');
  await pause(1500);

  await context.close();
  await page
    .video()!
    .saveAs(
      path.resolve(import.meta.dirname, '../test-results/tour-video/tour.webm'),
    );
});
