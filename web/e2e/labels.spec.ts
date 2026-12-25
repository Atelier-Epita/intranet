import { execFile } from 'node:child_process';
import { mkdir, readFile } from 'node:fs/promises';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { promisify } from 'node:util';
import { expect, test } from '@playwright/test';

const formats = [
  { id: 'mini', width_mm: 20, height_mm: 20, logo: false },
  { id: 'small', width_mm: 40, height_mm: 20, logo: true },
  { id: 'medium', width_mm: 62, height_mm: 29, logo: true },
  { id: 'large', width_mm: 90, height_mm: 50, logo: true },
];
const code = 'A-7K3QZ0MD';
const labels = new Map<string, string>();

test.setTimeout(60_000);
test.beforeAll(async ({ browserName }, info) => {
  const directory = info.outputPath(`${browserName}-labels`);
  await mkdir(directory, { recursive: true });
  // Exercise the real Go renderer; these fixtures need neither running services nor Docker.
  await promisify(execFile)('go', ['test', '-count=1', '-run', '^TestSVG$', './label'], {
    cwd: fileURLToPath(new URL('../../pkg', import.meta.url)),
    env: { ...process.env, LABEL_TEST_OUTPUT: directory },
  });
  for (const format of formats)
    labels.set(format.id, await readFile(join(directory, `${format.id}.svg`), 'utf8'));
});

interface BlobWindow {
  blobs: Map<string, Blob>;
}

test('all sticker formats preserve their code and travel from preview to print and download', async ({
  page,
}) => {
  const printed: Array<{ template: string; copies: number }> = [];
  await page.route('**/v1/**', async (route) => {
    const url = new URL(route.request().url());
    if (url.pathname === '/v1/auth/me')
      return route.fulfill({
        json: {
          id: 'camille',
          display_name: 'Camille',
          locale: 'fr',
          email: '',
          can_admin_mode: false,
          permissions: ['inventory.item.read', 'inventory.label.print'],
        },
      });
    if (url.pathname === '/v1/notifications/unread-count')
      return route.fulfill({ json: { count: 0 } });
    if (url.pathname.endsWith('/label-templates'))
      return route.fulfill({ json: { items: formats } });
    if (url.pathname.endsWith('/label.svg'))
      return route.fulfill({
        contentType: 'image/svg+xml',
        body: labels.get(url.searchParams.get('template') ?? 'medium') ?? '',
      });
    if (url.pathname.endsWith('/print-label')) {
      const input = route.request().postDataJSON();
      printed.push(input);
      return route.fulfill({ json: { item_id: 'i1', short_code: code, ...input } });
    }
    if (url.pathname === '/v1/inventory/items/i1')
      return route.fulfill({
        json: {
          id: 'i1',
          version: 1,
          name: 'Perceuse',
          kind: 'tool',
          status: 'available',
          site_id: 'paris',
          short_code: code,
          tags: [],
          photos: [],
          required_training_type_ids: [],
        },
      });
    return route.fulfill({ json: { items: [] } });
  });
  // The content security policy refuses to fetch blob: URLs: the previews are read where they are created.
  await page.addInitScript(() => {
    const blobs = new Map<string, Blob>();
    (window as unknown as BlobWindow).blobs = blobs;
    const create = URL.createObjectURL.bind(URL);
    URL.createObjectURL = (object) => {
      const url = create(object);
      if (object instanceof Blob) blobs.set(url, object);
      return url;
    };
  });
  await page.goto('/app/inventory?panel=item&id=i1&tab=label');
  const dialog = page.getByRole('dialog', { name: 'Perceuse' });
  const preview = dialog.getByRole('img', { name: new RegExp(code) });
  await expect(preview).toBeVisible();
  for (const id of ['medium', 'mini', 'small', 'large']) {
    const format = formats.find((f) => f.id === id);
    if (!format) throw new Error('missing format');
    if (id !== 'medium') {
      await dialog.getByRole('button', { name: /Format de l'étiquette/ }).click();
      await page
        .getByRole('option', { name: new RegExp(`${format.width_mm} × ${format.height_mm} mm`) })
        .click();
    }
    await expect
      .poll(async () =>
        preview.evaluate(async (img) => {
          const svg =
            (await (window as unknown as BlobWindow).blobs
              .get((img as HTMLImageElement).src)
              ?.text()) ?? '';
          return new DOMParser()
            .parseFromString(svg, 'image/svg+xml')
            .documentElement.getAttribute('data-template');
        }),
      )
      .toBe(id);
    const overflow = await page.evaluate((markup) => {
      const host = document.createElement('div');
      host.style.cssText = 'position:fixed;left:-10000px;visibility:hidden';
      host.innerHTML = markup;
      document.body.append(host);
      const svg = host.querySelector('svg');
      if (!svg) throw new Error('missing SVG');
      const result = [...svg.querySelectorAll('text')]
        .filter((text) => {
          const box = text.getBBox();
          return (
            box.x < 0 ||
            box.y < 0 ||
            box.x + box.width > svg.viewBox.baseVal.width + 1 ||
            box.y + box.height > svg.viewBox.baseVal.height + 1
          );
        })
        .map((text) => text.textContent);
      const code = svg.querySelector('[data-part="code"]')?.textContent;
      host.remove();
      return { result, code };
    }, labels.get(id) ?? '');
    expect(overflow).toEqual({ result: [], code });
    await dialog.getByRole('button', { name: "Imprimer l'étiquette" }).click();
    await expect.poll(() => printed.at(-1)?.template).toBe(id);
  }
  const [download] = await Promise.all([
    page.waitForEvent('download'),
    dialog.getByRole('button', { name: 'Télécharger le SVG' }).click(),
  ]);
  expect(download.suggestedFilename()).toBe(`${code}-large.svg`);
  expect(printed.map((job) => job.template)).toEqual(['medium', 'mini', 'small', 'large']);
  await page.setViewportSize({ width: 360, height: 800 });
  await expect
    .poll(() => page.evaluate(() => document.documentElement.scrollWidth <= innerWidth))
    .toBe(true);
});
