import { type Browser, expect, test } from '@playwright/test';
import { mockApi } from './fixtures';

/** Opens the app in a separate browser profile signed in to the shared `account`. */
async function signIn(browser: Browser, account: Record<string, unknown>) {
  const page = await (await browser.newContext()).newPage();
  const patches: unknown[] = [];
  await mockApi(page, { permissions: ['events.event.read'] });
  await page.route('**/v1/members/{me,camille}', async (route) => {
    if (route.request().method() === 'PATCH') {
      patches.push(route.request().postDataJSON());
      Object.assign(account, route.request().postDataJSON());
    }
    await route.fulfill({ json: account });
  });
  await page.goto('/app');
  return { page, patches };
}

test('language and theme follow the account, widths stay in the browser', async ({ browser }) => {
  const account = { id: 'camille', locale: 'fr', onboarding_required: false };
  const first = await signIn(browser, account);
  await expect.poll(() => account).toMatchObject({ locale: 'fr', theme: 'light' });
  await first.page.getByRole('separator', { name: 'Redimensionner le menu' }).press('End');
  await first.page.getByRole('button', { name: 'Menu utilisateur' }).click();
  await first.page.getByRole('button', { name: 'Thème sombre' }).click();
  await first.page.getByLabel('Langue').selectOption('en');
  await expect.poll(() => account).toMatchObject({ locale: 'en', theme: 'dark' });

  const second = await signIn(browser, account);
  const html = second.page.locator('html');
  await expect(html).toHaveAttribute('data-theme', 'dark');
  await expect(html).toHaveAttribute('lang', 'en');
  await expect(second.page.getByRole('link', { name: 'Dashboard' }).first()).toBeVisible();
  const main = await second.page.getByRole('main').boundingBox();
  expect(main?.x).toBeCloseTo(192, 0);

  // A choice made on the public pages is kept when coming back.
  await second.page.goto('/');
  await second.page.getByRole('button', { name: 'Dark theme' }).first().click();
  await second.page.goto('/app');
  await expect.poll(() => account).toMatchObject({ locale: 'en', theme: 'light' });
  await expect(html).toHaveAttribute('data-theme', 'light');
  expect(second.patches).toEqual([{ theme: 'light' }]);
});
