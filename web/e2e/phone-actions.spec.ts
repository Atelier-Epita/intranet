import { expect, test } from '@playwright/test';

const item = {
  id: 'i1',
  version: 1,
  kind: 'tool',
  name: 'Perceuse',
  status: 'available',
  short_code: 'A7K1',
  site_id: 'paris',
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
};

test.use({ viewport: { width: 360, height: 740 } });

test('phones show one line of actions, the others in a list', async ({ page }) => {
  await page.route('**/v1/**', (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path === '/v1/auth/me') {
      return route.fulfill({
        json: {
          id: 'camille',
          display_name: 'Camille',
          locale: 'fr',
          email: '',
          permissions: [
            'inventory.item.read',
            'inventory.item.update',
            'inventory.item.delete',
            'borrowing.sheet.create',
          ],
          can_admin_mode: false,
        },
      });
    }
    if (path === '/v1/inventory/items/i1') return route.fulfill({ json: item });
    return route.fulfill({ json: { items: [] } });
  });
  await page.goto('/app/inventory?panel=item&id=i1');
  const details = page.getByRole('dialog', { name: 'Perceuse' });
  const more = details.getByRole('button', { name: 'Plus', exact: true });
  const borrow = details.getByRole('link', { name: 'Emprunter cet objet' }).last();
  await expect(borrow).toBeVisible();
  const [a, b] = [await borrow.boundingBox(), await more.boundingBox()];
  expect(Math.abs((a?.y ?? 0) - (b?.y ?? 99))).toBeLessThan(2);

  await more.click();
  await page
    .getByRole('dialog', { name: 'Actions' })
    .getByRole('button', { name: 'Changer le statut' })
    .click();
  const form = page.getByRole('dialog', { name: 'Changer le statut' });
  await expect(form).toBeVisible();
  await form.getByRole('button', { name: 'Annuler' }).click();
  await expect(form).toHaveCount(0);
  await expect(details).toBeVisible();
});
