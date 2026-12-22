import { expect, type Page, test } from '@playwright/test';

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

test.use({ viewport: { width: 360, height: 740 }, hasTouch: true });

async function mockAPI(page: Page) {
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
}

test('phones show one line of actions, the others in a list', async ({ page }) => {
  await mockAPI(page);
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

test('phones close a window by swiping it down', async ({ page, browserName }) => {
  test.skip(browserName !== 'chromium', 'touch gestures are sent through the Chromium protocol');
  await mockAPI(page);
  await page.goto('/app/inventory?panel=item&id=i1');
  const details = page.getByRole('dialog', { name: 'Perceuse' });
  await expect(details.getByRole('link', { name: 'Emprunter cet objet' }).last()).toBeVisible();
  const session = await page.context().newCDPSession(page);
  const drag = async (dy: number) => {
    const at = (y: number) => [{ x: 180, y }];
    await session.send('Input.dispatchTouchEvent', { type: 'touchStart', touchPoints: at(40) });
    for (let i = 1; i <= 10; i++) {
      await session.send('Input.dispatchTouchEvent', {
        type: 'touchMove',
        touchPoints: at(40 + (dy * i) / 10),
      });
    }
    // Held still before letting go, so that only the distance counts.
    await page.waitForTimeout(150);
    await session.send('Input.dispatchTouchEvent', { type: 'touchEnd', touchPoints: [] });
  };
  await drag(50);
  await page.waitForTimeout(500);
  await expect(details).toBeVisible();
  await drag(300);
  await expect(details).toHaveCount(0);
  expect(new URL(page.url()).searchParams.has('panel')).toBe(false);
});
