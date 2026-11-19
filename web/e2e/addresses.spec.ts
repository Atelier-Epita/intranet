import { expect, type Page, test } from '@playwright/test';

const suggestion = {
  country: 'StreetAddress',
  street: 'Rue Voltaire',
  fulltext: '14 bis Rue Voltaire, 75011 Paris',
  zipcode: '75011',
  city: 'Paris',
  kind: 'housenumber',
};

async function session(page: Page) {
  await page.route('**/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path === '/v1/auth/me')
      return route.fulfill({
        json: {
          id: 'camille',
          display_name: 'Camille',
          locale: 'fr',
          email: '',
          can_admin_mode: false,
          permissions: [
            'finance.customer.read',
            'finance.customer.create',
            'settings.organization.read',
            'settings.organization.update',
            'settings.site.read',
            'settings.site.manage',
          ],
        },
      });
    if (path === '/v1/notifications/unread-count') return route.fulfill({ json: { count: 0 } });
    if (path === '/v1/authz/settings/organization')
      return route.fulfill({
        json: {
          association_name: "L'Atelier",
          address: 'Ancienne adresse\nBâtiment A',
          host_address: '',
        },
      });
    return route.fulfill({ json: { items: [] } });
  });
}

test('customer addresses recover silently from 429 and preserve the complement', async ({
  page,
}) => {
  await session(page);
  const calls: { time: number; text: string | null; headers: Record<string, string> }[] = [];
  await page.route('https://data.geopf.fr/geocodage/completion/**', async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    calls.push({
      time: Date.now(),
      text: url.searchParams.get('text'),
      headers: request.headers(),
    });
    expect(url.searchParams.get('type')).toBe('StreetAddress');
    if (calls.length === 1)
      return route.fulfill({
        status: 429,
        headers: {
          'Access-Control-Allow-Origin': '*',
          'Access-Control-Expose-Headers': 'Retry-After',
          'Retry-After': '3',
        },
        body: 'Too many requests',
      });
    return route.fulfill({
      headers: { 'Access-Control-Allow-Origin': '*' },
      json: { status: 'OK', results: [suggestion] },
    });
  });
  let saved: unknown;
  await page.route('**/v1/finance/customers', async (route) => {
    if (route.request().method() === 'POST') {
      saved = route.request().postDataJSON();
      return route.fulfill({ json: { id: 'customer-1', ...(saved as object) } });
    }
    return route.fulfill({ json: { items: [] } });
  });
  await page.goto('/app/finance/customers?modal=party&id=new');
  const dialog = page.getByRole('dialog', { name: 'Nouveau client' });
  await dialog.getByRole('textbox', { name: /Raison sociale/ }).fill('Client');
  await dialog.getByRole('textbox', { name: "Complément d'adresse" }).fill('Bâtiment A');
  const input = dialog.getByRole('combobox', { name: 'Adresse', exact: true });
  await input.fill('14 bis rue');
  await expect.poll(() => calls.length).toBe(1);
  await expect(page.getByRole('alert')).toHaveCount(0);
  await input.fill('14 bis rue Voltaire');
  await expect(page.getByRole('option', { name: suggestion.fulltext })).toBeVisible({
    timeout: 10_000,
  });
  expect(calls).toHaveLength(2);
  const [first, second] = calls;
  if (!first || !second) throw new Error('Missing completion requests');
  expect(second.time - first.time).toBeGreaterThanOrEqual(3000);
  expect(second.text).toBe('14 bis rue Voltaire');
  expect(first.headers.authorization).toBeUndefined();
  expect(first.headers.cookie).toBeUndefined();
  expect(first.headers['x-atl-admin-mode']).toBeUndefined();
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('Enter');
  await expect(input).toHaveValue('14 bis Rue Voltaire');
  await expect(dialog.getByRole('textbox', { name: 'Code postal' })).toHaveValue('75011');
  await expect(dialog.getByRole('textbox', { name: 'Ville', exact: true })).toHaveValue('Paris');
  await expect(dialog.getByRole('textbox', { name: "Complément d'adresse" })).toHaveValue(
    'Bâtiment A',
  );
  await dialog.getByRole('button', { name: 'Enregistrer', exact: true }).click();
  await expect
    .poll(() => saved)
    .toMatchObject({
      address: {
        line1: '14 bis Rue Voltaire',
        line2: 'Bâtiment A',
        postal_code: '75011',
        city: 'Paris',
        country: 'FR',
      },
    });
});

test('site and multiline organization addresses accept suggestions on narrow screens', async ({
  page,
}) => {
  await session(page);
  await page.setViewportSize({ width: 360, height: 800 });
  await page.route('https://data.geopf.fr/geocodage/completion/**', (route) =>
    route.fulfill({
      headers: { 'Access-Control-Allow-Origin': '*' },
      json: { status: 'OK', results: [suggestion] },
    }),
  );
  await page.goto('/app/admin/organization?modal=site&item=new');
  const site = page.getByRole('dialog', { name: 'Ajouter un site' });
  const input = site.getByRole('combobox', { name: 'Adresse', exact: true });
  await input.fill('14 bis rue');
  await page.getByRole('option', { name: suggestion.fulltext }).click();
  await expect(input).toHaveValue(suggestion.fulltext);
  await expect(site).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);

  await page.goto('/app/admin/organization?modal=organization&item=legal');
  const organization = page.getByRole('dialog', { name: 'Mentions légales' });
  const address = organization.getByRole('textbox', { name: 'Adresse', exact: true });
  await expect(address).toHaveValue('Ancienne adresse\nBâtiment A');
  await address.fill('14 bis rue');
  await organization.getByRole('button', { name: suggestion.fulltext }).click();
  await expect(address).toHaveValue(suggestion.fulltext);
  await address.fill(`${suggestion.fulltext}\nBâtiment B`);
  await organization.getByRole('textbox', { name: 'SIRET' }).click();
  await expect(address).toHaveValue(`${suggestion.fulltext}\nBâtiment B`);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
});

test('postal code hints refresh selected addresses and reuse only matching cached results', async ({
  page,
}) => {
  await session(page);
  const calls: URL[] = [];
  await page.route('https://data.geopf.fr/geocodage/completion/**', (route) => {
    const url = new URL(route.request().url());
    calls.push(url);
    const zipcode = url.searchParams.get('zipcode') ?? '75011';
    const city = zipcode === '69002' ? 'Lyon' : 'Paris';
    return route.fulfill({
      headers: { 'Access-Control-Allow-Origin': '*' },
      json: {
        status: 'OK',
        results: [
          { ...suggestion, zipcode, city, fulltext: `14 bis Rue Voltaire, ${zipcode} ${city}` },
        ],
      },
    });
  });
  await page.goto('/app/finance/customers?modal=party&id=new');
  const dialog = page.getByRole('dialog', { name: 'Nouveau client' });
  const postalCode = dialog.getByRole('textbox', { name: 'Code postal' });
  const input = dialog.getByRole('combobox', { name: 'Adresse', exact: true });
  await postalCode.fill('75011');
  await input.fill('14 bis Rue Voltaire');
  await page.getByRole('option', { name: suggestion.fulltext }).click();
  await expect(dialog.getByRole('textbox', { name: 'Ville', exact: true })).toHaveValue('Paris');
  expect(calls).toHaveLength(1);
  expect(calls[0]?.searchParams.get('zipcode')).toBe('75011');

  await postalCode.fill('69002');
  await input.focus();
  await page.getByRole('option', { name: '14 bis Rue Voltaire, 69002 Lyon' }).click();
  await expect(dialog.getByRole('textbox', { name: 'Ville', exact: true })).toHaveValue('Lyon');
  expect(calls).toHaveLength(2);
  expect(calls[1]?.searchParams.get('zipcode')).toBe('69002');
  expect(calls[1]?.searchParams.get('text')).toBe('14 bis Rue Voltaire');

  await postalCode.fill('75011');
  await input.focus();
  await page.getByRole('option', { name: suggestion.fulltext }).click();
  await expect(dialog.getByRole('textbox', { name: 'Ville', exact: true })).toHaveValue('Paris');
  expect(calls).toHaveLength(2);
});
