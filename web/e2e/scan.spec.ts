import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import { expect, type Page, test } from '@playwright/test';

const shelf = {
  id: 'l2',
  site_id: 'paris',
  type: 'shelf',
  name: 'Étagère 2',
  short_code: 'L-7K3QZ0MD',
  ancestors: [{ id: 'l1', name: 'Salle A', type: 'room' }],
};
const base = { version: 1, kind: 'tool', site_id: 'paris', location_id: 'l2' };
const items = [
  { ...base, id: 'i1', name: 'Perceuse', status: 'available', short_code: 'A-00000001' },
  { ...base, id: 'i2', name: 'Scie sauteuse', status: 'borrowed', short_code: 'A-00000002' },
];

test.use({ viewport: { width: 390, height: 844 }, hasTouch: true });

async function mockAPI(page: Page) {
  await page.route('**/v1/**', (route) => {
    const url = new URL(route.request().url());
    if (url.pathname === '/v1/auth/me') {
      return route.fulfill({
        json: {
          id: 'camille',
          display_name: 'Camille',
          locale: 'fr',
          email: '',
          permissions: ['inventory.item.read', 'inventory.location.read'],
          can_admin_mode: false,
        },
      });
    }
    if (/\/locations\/(by-code\/L-7K3QZ0MD|l2)$/.test(url.pathname)) {
      return route.fulfill({ json: shelf });
    }
    if (url.pathname === '/v1/inventory/items' && url.searchParams.get('location') === 'l2') {
      return route.fulfill({ json: { items } });
    }
    return route.fulfill({ json: { items: [] } });
  });
}

/** Replaces the camera by one filming a real label, slightly tilted on a grey bench. */
async function filmLabel(page: Page) {
  const svg = await readFile(
    fileURLToPath(new URL('./assets/location-label.svg', import.meta.url)),
    'utf8',
  );
  await page.addInitScript((label) => {
    const film = async () => {
      const image = new Image();
      image.src = `data:image/svg+xml,${encodeURIComponent(label)}`;
      await image.decode();
      const canvas = document.createElement('canvas');
      canvas.width = 1280;
      canvas.height = 720;
      const context = canvas.getContext('2d') as CanvasRenderingContext2D;
      const draw = () => {
        context.setTransform(1, 0, 0, 1, 0, 0);
        context.fillStyle = '#8a8a86';
        context.fillRect(0, 0, 1280, 720);
        context.translate(640, 360);
        context.rotate(0.12);
        context.drawImage(image, -260, -130, 520, 260);
      };
      draw();
      setInterval(draw, 50);
      return canvas.captureStream(20);
    };
    Object.defineProperty(navigator, 'mediaDevices', {
      configurable: true,
      value: { getUserMedia: film },
    });
  }, svg);
}

test('the QR button reads a location label and lists what belongs there', async ({ page }) => {
  await mockAPI(page);
  await filmLabel(page);
  await page.goto('/app');
  await page.getByRole('button', { name: 'Scanner un QR code ou créer' }).click();

  const reader = page.getByRole('dialog', { name: 'Scanner un QR code' });
  await expect(reader.getByText('Étagère 2')).toBeVisible({ timeout: 15_000 });
  // The QR code fills the left half of the label, filmed at the centre of the picture.
  const picture = await reader.getByRole('button', { name: /scanner à nouveau/ }).boundingBox();
  const outline = await reader.getByTestId('qr-outline').boundingBox();
  if (!picture || !outline) throw new Error('nothing outlined');
  expect(outline.x).toBeGreaterThan(picture.x);
  expect(outline.x + outline.width).toBeLessThan(picture.x + picture.width / 2 + 12);
  expect(outline.width / outline.height).toBeGreaterThan(0.9);
  expect(outline.width / outline.height).toBeLessThan(1.1);

  // Pressing the picture scans again, and finds the label again.
  await reader.getByRole('button', { name: /scanner à nouveau/ }).tap();
  await expect(reader.getByTestId('qr-outline')).toHaveCount(0);
  await expect(reader.getByTestId('qr-outline')).toBeVisible({ timeout: 15_000 });
  await reader.getByRole('button', { name: 'Ouvrir' }).tap();

  const details = page.getByRole('dialog', { name: 'Étagère 2' });
  await expect(details).toBeVisible();
  const stored = details.getByRole('list', { name: 'À ranger ici' });
  await expect(stored.getByRole('link')).toHaveCount(2);
  await expect(stored.getByRole('link', { name: /Scie sauteuse/ })).toContainText('Emprunté');
  expect(new URL(page.url()).searchParams.get('id')).toBe('l2');
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});

test('a photo of the label works without a live camera', async ({ page }) => {
  await mockAPI(page);
  await page.addInitScript(() => {
    Object.defineProperty(navigator, 'mediaDevices', { configurable: true, value: undefined });
  });
  await page.goto('/app');
  await page.getByRole('button', { name: 'Scanner un QR code ou créer' }).click();
  // Photographs the label with the page itself: a 12-megapixel JPEG, like a phone.
  const svg = await readFile(
    fileURLToPath(new URL('./assets/location-label.svg', import.meta.url)),
    'utf8',
  );
  const jpeg = await page.evaluate(async (label) => {
    const image = new Image();
    image.src = `data:image/svg+xml,${encodeURIComponent(label)}`;
    await image.decode();
    const canvas = document.createElement('canvas');
    canvas.width = 3000;
    canvas.height = 4000;
    const context = canvas.getContext('2d') as CanvasRenderingContext2D;
    context.fillStyle = '#8a8a86';
    context.fillRect(0, 0, 3000, 4000);
    context.drawImage(image, 900, 1700, 1200, 600);
    return canvas.toDataURL('image/jpeg', 0.85).split(',')[1] ?? '';
  }, svg);
  await page.getByLabel('Photographier l’étiquette').setInputFiles({
    name: 'label.jpg',
    mimeType: 'image/jpeg',
    buffer: Buffer.from(jpeg, 'base64'),
  });
  await expect(page.getByRole('dialog', { name: 'Étagère 2' })).toBeVisible({ timeout: 15_000 });
});
