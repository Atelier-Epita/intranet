import { expect, type Locator, type Page, test } from '@playwright/test';
import { mockApi } from './fixtures';

const SIZES = [
  [360, 740],
  [768, 1024],
  [1024, 768],
  [1440, 900],
  [1920, 1080],
  [3440, 1440],
] as const;

async function box(locator: Locator) {
  const found = await locator.boundingBox();
  if (!found) throw new Error('element not visible');
  return found;
}

async function drag(page: Page, handle: Locator, by: number) {
  const { x, y, width, height } = await box(handle);
  await page.mouse.move(x + width / 2, y + height / 2);
  await page.mouse.down();
  await page.mouse.move(x + width / 2 + by, y + height / 2, { steps: 5 });
  await page.mouse.up();
}

const overflow = (page: Page) =>
  page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);

test('the main page, its top bar and its lower bar use the whole width', async ({ page }) => {
  await mockApi(page);
  await page.goto('/');
  for (const [width, height] of SIZES) {
    await page.setViewportSize({ width, height });
    for (const role of ['banner', 'main', 'contentinfo'] as const) {
      expect((await box(page.getByRole(role))).width, `${role} at ${width}`).toBe(width);
    }
    const logo = await box(page.getByRole('banner').getByRole('link').first());
    expect(logo.x, `gutter at ${width}`).toBeLessThanOrEqual(width * 0.06);
    expect(await overflow(page), `overflow at ${width}`).toBeLessThanOrEqual(0);
  }
});

test('the interface grows with the screen', async ({ page }) => {
  await mockApi(page, { permissions: ['events.event.read'] });
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto('/app');
  const link = page.getByRole('navigation', { name: 'Modules' }).first().getByRole('link').first();
  const before = (await box(link)).height;
  await page.setViewportSize({ width: 2560, height: 1440 });
  expect((await box(link)).height / before).toBeCloseTo(1.25, 1);
  const main = await box(page.getByRole('main'));
  expect(main.x + main.width).toBeCloseTo(2560, 0);
});

test('the sidebar is resized, folded to its icons and remembered', async ({ page }) => {
  await mockApi(page, { permissions: ['events.event.read', 'inventory.item.read'] });
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto('/app');
  const handle = page.getByRole('separator', { name: 'Redimensionner le menu' });
  const main = page.getByRole('main');
  const label = page.getByRole('navigation', { name: 'Modules' }).first().getByText('Inventaire');
  await expect(label).toBeVisible();
  const textSize = () => label.evaluate((el) => Number.parseFloat(getComputedStyle(el).fontSize));
  const initial = await textSize();

  // The room beside the longest label stays the same while the text follows the width.
  const longest = page
    .getByRole('navigation', { name: 'Modules' })
    .first()
    .getByText('Tableau de bord');
  const gap = async () => {
    const text = await box(longest);
    return (await box(main)).x - text.x - text.width;
  };
  const cut = () => longest.evaluate((el) => el.scrollWidth > el.clientWidth);
  for (const by of [-11, 27, 44]) {
    await drag(page, handle, by);
    expect(await gap(), `gap after ${by}`).toBeGreaterThan(12);
    expect(await gap(), `gap after ${by}`).toBeLessThan(26);
    expect(await cut(), `label cut after ${by}`).toBe(false);
  }
  expect((await box(main)).x).toBeCloseTo(252, 0);
  expect(await textSize()).toBeGreaterThan(initial);
  await page.reload();
  await expect.poll(async () => (await box(main)).x).toBeCloseTo(252, 0);

  await drag(page, handle, -300);
  expect((await box(main)).x).toBeCloseTo(72, 0);
  await expect(page.getByRole('link', { name: 'Inventaire' }).first()).toBeVisible();
  expect(await overflow(page)).toBeLessThanOrEqual(0);

  await handle.press('ArrowRight');
  expect((await box(main)).x).toBeCloseTo(180, 0);
  await handle.dblclick();
  expect((await box(main)).x).toBeCloseTo(192, 0);
});

test('a window is resized, its fields follow and it stays open', async ({ page }) => {
  await mockApi(page, { permissions: ['events.event.read', 'events.event.create'] });
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto('/app/events?modal=event-new');
  const dialog = page.getByRole('dialog', { name: 'Nouvel événement' });
  await expect(dialog).toBeVisible();
  // The opening animation scales the window.
  await expect.poll(async () => (await box(dialog)).width).toBeCloseTo(992, 0);
  const handle = page.getByRole('separator', { name: 'Redimensionner la fenêtre' });
  const start = dialog.getByRole('group', { name: /^Début/ }).first();
  const end = dialog.getByRole('group', { name: /^Fin/ }).first();
  expect((await box(start)).y).toBeCloseTo((await box(end)).y, 0);

  await drag(page, handle, -250);
  await expect(dialog).toBeVisible();
  expect((await box(dialog)).width).toBeCloseTo(492, 0);
  expect((await box(end)).y).toBeGreaterThan((await box(start)).y + 20);

  await drag(page, handle, 1000);
  await expect(dialog).toBeVisible();
  expect((await box(dialog)).width).toBeLessThanOrEqual(1440);
  expect(await overflow(page)).toBeLessThanOrEqual(0);
});
