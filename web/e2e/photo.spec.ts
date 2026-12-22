import { expect, test } from '@playwright/test';

test.use({ viewport: { width: 390, height: 844 }, hasTouch: true });

test('the photo button takes a photo and works again after closing it', async ({ page }) => {
  await page.addInitScript(() => {
    const film = async () => {
      const canvas = document.createElement('canvas');
      canvas.width = 640;
      canvas.height = 480;
      const context = canvas.getContext('2d') as CanvasRenderingContext2D;
      setInterval(() => context.fillRect(0, 0, 640, 480), 50);
      return canvas.captureStream(20);
    };
    Object.defineProperty(navigator, 'mediaDevices', {
      configurable: true,
      value: { getUserMedia: film },
    });
  });
  let uploads = 0;
  await page.route('**/v1/**', (route) => {
    const path = new URL(route.request().url()).pathname;
    const item = { id: 'i1', version: 1, kind: 'tool', name: 'Perceuse', status: 'available' };
    if (path === '/v1/auth/me') {
      const permissions = ['inventory.item.read', 'inventory.item.update'];
      return route.fulfill({
        json: { id: 'c', display_name: 'C', locale: 'fr', email: '', permissions },
      });
    }
    if (path === '/v1/inventory/items/i1') {
      return route.fulfill({ json: { ...item, short_code: 'A-00000001', site_id: 'paris' } });
    }
    if (path === '/v1/files') {
      uploads++;
      return route.fulfill({ json: { id: 'f1' } });
    }
    return route.fulfill({ json: { items: [] } });
  });
  await page.goto('/app/inventory?panel=item&id=i1');
  const take = page.getByRole('button', { name: 'Prendre une photo' });
  const shoot = page.getByRole('button', { name: 'Prendre la photo' });
  for (let i = 0; i < 3; i++) {
    await take.tap();
    await expect(shoot).toBeEnabled();
    // The camera fills the screen, once its opening animation is over.
    const camera = page.getByLabel('Aperçu de la caméra');
    await expect.poll(() => camera.boundingBox()).toEqual({ x: 0, y: 0, width: 390, height: 844 });
    await page.getByRole('button', { name: 'Fermer la caméra' }).tap();
    await expect(shoot).toHaveCount(0);
  }
  expect(uploads).toBe(0);
  await take.tap();
  await shoot.tap();
  await expect.poll(() => uploads).toBe(1);

  // The gallery button opens again after a picker closed without a file.
  for (let i = 0; i < 2; i++) {
    const chooser = page.waitForEvent('filechooser');
    await page.locator('label', { hasText: 'Choisir une photo' }).tap();
    await chooser;
  }
});
