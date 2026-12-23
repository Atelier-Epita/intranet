import { expect, type Page, test } from '@playwright/test';
import { mockApi } from './fixtures';

const PERMISSIONS = [
  'events.event.read',
  'finance.quote.read',
  'finance.invoice.read',
  'sales.order.read',
  'sales.product.read',
  'authz.role.read',
  'audit.record.read',
];

const entry = (page: Page, name: string) =>
  page.getByRole('navigation', { name: 'Modules' }).first().getByRole('link', { name });
const panel = (page: Page, name: string) => page.getByRole('navigation', { name, exact: true });

test.beforeEach(async ({ page }) => {
  await mockApi(page, { permissions: PERMISSIONS });
  await page.setViewportSize({ width: 1440, height: 700 });
  await page.goto('/app');
});

test('hovering a module shows its sections, which open with a click', async ({ page }) => {
  await entry(page, 'Finances').hover();
  await expect(panel(page, 'Finances').getByRole('link')).toHaveText([
    'Tableau',
    'Devis',
    'Factures',
    'Paiements',
  ]);
  await entry(page, 'Ventes').hover();
  await expect(panel(page, 'Ventes')).toBeVisible();
  await expect(panel(page, 'Finances')).toHaveCount(0);

  // The panel touches the sidebar and stays open while the pointer goes to it.
  const row = await entry(page, 'Ventes').boundingBox();
  const box = await panel(page, 'Ventes').boundingBox();
  expect(Math.abs((box?.x ?? 0) - (row?.x ?? 0) - (row?.width ?? 0))).toBeLessThan(4);
  const orders = panel(page, 'Ventes').getByRole('link', { name: 'Commandes' });
  await orders.hover();
  await page.waitForTimeout(500);
  await orders.click();
  await expect(page).toHaveURL(/\/app\/sales\/orders$/);
  await expect(panel(page, 'Ventes')).toHaveCount(0);
});

test('the panel closes when the pointer leaves; other modules have none', async ({ page }) => {
  await entry(page, 'Administration').hover();
  const admin = panel(page, 'Administration');
  await expect(admin).toBeVisible();
  const box = await admin.boundingBox();
  expect((box?.y ?? 0) + (box?.height ?? 0)).toBeLessThanOrEqual(700);
  await page.mouse.move(1000, 300);
  await expect(admin).toHaveCount(0);
  await expect(entry(page, 'Événements')).not.toHaveAttribute('aria-expanded');
});

test('the panel works from the keyboard', async ({ page }) => {
  const sales = entry(page, 'Ventes');
  await sales.focus();
  await sales.press('ArrowRight');
  const links = panel(page, 'Ventes').getByRole('link');
  await expect(links.first()).toBeFocused();
  await page.keyboard.press('ArrowDown');
  await expect(links.nth(1)).toBeFocused();
  await page.keyboard.press('Escape');
  await expect(links).toHaveCount(0);
  await expect(sales).toBeFocused();
  await expect(sales).toHaveAttribute('aria-expanded', 'false');
});
