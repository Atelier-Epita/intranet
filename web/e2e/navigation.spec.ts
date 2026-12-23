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

test('production staff follow the work in the projects, old links included', async ({ page }) => {
  await mockApi(page, {
    permissions: ['projects.item.read'],
    routes: { '/v1/projects/items/U1': { id: 'U1', project_id: 'PR1' } },
  });
  await page.goto('/app');
  await expect(page.getByRole('link', { name: 'Ventes' })).toHaveCount(0);
  await page.getByRole('link', { name: 'Projets' }).first().click();
  await expect(page).toHaveURL((url) => url.pathname === '/app/projects');
  // Firefox aborts a new navigation while the previous page is still settling.
  await expect(page.getByRole('heading', { name: 'Projets', level: 1 })).toBeVisible();
  await page.goto('/app/sales/production?panel=item&id=U1');
  await expect(page).toHaveURL(/\/app\/projects\?panel=project&id=PR1&tab=production.*item=U1/);
  await page.goto('/app/sales/production');
  await expect(page).toHaveURL(/\/app\/projects$/);
});
