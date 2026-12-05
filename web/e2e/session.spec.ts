import { expect, test } from '@playwright/test';
import { mockApi } from './fixtures';

test('a missing session sends the visitor to the OIDC login and remembers the target', async ({
  page,
}) => {
  await mockApi(page);
  await page.goto('/app/events');
  await expect(page).toHaveURL(
    (url) =>
      url.pathname === '/v1/auth/login' && url.searchParams.get('redirect') === '/app/events',
  );
});

test('the login page is shown when dev login is enabled', async ({ page }) => {
  await mockApi(page, { devLogin: true });
  await page.goto('/app/events');
  await expect(page).toHaveURL(
    (url) => url.pathname === '/login' && url.searchParams.get('redirect') === '/app/events',
  );
  await expect(page.getByRole('heading', { name: "Connexion à l'intranet" })).toBeVisible();
});

test('a user without finance rights is sent back to the dashboard', async ({ page }) => {
  await mockApi(page, { permissions: ['events.event.read'] });
  await page.goto('/app/finance');
  await expect(page).toHaveURL((url) => url.pathname === '/app');
  await expect(page.getByRole('navigation', { name: 'Modules' }).first()).toBeVisible();
});
