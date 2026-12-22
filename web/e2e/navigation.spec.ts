import { expect, test } from '@playwright/test';
import { mockApi } from './fixtures';

test.beforeEach(async ({ page }) => {
  await mockApi(page, { permissions: ['events.event.read', 'inventory.item.read'] });
});

test('the side navigation lists only the modules the user may open', async ({ page }) => {
  await page.goto('/app');
  const links = page.getByRole('navigation', { name: 'Modules' }).first().getByRole('link');
  await expect(links).toHaveText(['Tableau de bord', 'Événements', 'Inventaire']);
});

test('following a module link opens it and marks it as the current page', async ({ page }) => {
  await page.goto('/app');
  const nav = page.getByRole('navigation', { name: 'Modules' }).first();
  await nav.getByRole('link', { name: 'Inventaire' }).click();
  await expect(page).toHaveURL((url) => url.pathname === '/app/inventory');
  await expect(nav.getByRole('link', { name: 'Inventaire' })).toHaveAttribute(
    'aria-current',
    'page',
  );
  await expect(nav.getByRole('link', { name: 'Tableau de bord' })).not.toHaveAttribute(
    'aria-current',
    'page',
  );
});

test('production staff open the sales module on their first section', async ({ page }) => {
  await mockApi(page, { permissions: ['sales.item.read'] });
  await page.goto('/app');
  await page.getByRole('link', { name: 'Ventes' }).click();
  await expect(page).toHaveURL(/\/app\/sales\/production$/);
  await expect(page.getByRole('heading', { name: 'Production' })).toBeVisible();
});
