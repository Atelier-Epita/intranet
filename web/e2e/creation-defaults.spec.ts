import { expect, test } from '@playwright/test';

test.use({ timezoneId: 'Europe/Paris' });

const recentItem = {
  id: '01J0000000000000000000000A',
  name: 'Visseuse',
  kind: 'tool',
  version: 1,
  short_code: 'A-12345678',
  site_id: 'strasbourg',
  status: 'available',
  tags: [],
  photos: [],
  required_training_type_ids: [],
  last_used_at: '2026-10-09T12:00:00Z',
};

test.beforeEach(async ({ page }) => {
  await page.route('**/v1/**', async (route) => {
    const url = new URL(route.request().url());
    if (url.pathname === '/v1/notifications/unread-count')
      return route.fulfill({ json: { count: 0 } });
    if (url.pathname === '/v1/auth/me')
      return route.fulfill({
        json: {
          id: 'camille',
          display_name: 'Camille',
          locale: 'fr',
          email: '',
          can_admin_mode: false,
          permissions: [
            'events.event.read',
            'events.event.create',
            'borrowing.sheet.read',
            'borrowing.sheet.create',
            'inventory.item.read',
            'inventory.item.create',
          ],
        },
      });
    if (url.pathname === '/v1/members/me')
      return route.fulfill({ json: { site_ids: ['strasbourg'] } });
    if (url.pathname === '/v1/authz/settings/sites')
      return route.fulfill({
        json: {
          items: [
            { id: 'paris', name: 'Paris', address: '' },
            { id: 'strasbourg', name: 'Strasbourg', address: '' },
          ],
        },
      });
    if (url.pathname === '/v1/inventory/items')
      return route.fulfill({ json: { items: [recentItem] } });
    if (url.pathname.startsWith('/v1/inventory/items/')) return route.fulfill({ json: recentItem });
    return route.fulfill({ json: { items: [] } });
  });
});

test('new events default to the member site and public visibility, and adjust the end time', async ({
  page,
}) => {
  await page.goto('/app/events?modal=event-new&start=2026-10-31T23%3A30');
  const dialog = page.getByRole('dialog', { name: 'Nouvel événement' });
  await expect(dialog.getByRole('button', { name: /Site/ })).toContainText('Strasbourg');
  await expect(dialog.getByRole('radio', { name: /^Public/ })).toBeChecked();
  const start = dialog.getByLabel(/^Début : heure/);
  const end = dialog.getByLabel(/^Fin : heure/);
  await expect(end).toHaveValue('00:30');
  await start.fill('13:00');
  await expect(end).toHaveValue('14:00');
  await end.fill('15:00');
  await start.fill('13:30');
  await expect(end).toHaveValue('15:00');
  await start.fill('16:00');
  await expect(end).toHaveValue('17:00');
  await dialog.getByRole('combobox', { name: 'Rechercher un objet' }).click();
  await expect(page.getByRole('option', { name: /Visseuse/ })).toBeVisible();
});

test('borrowing offers recent available items before typing and defaults the return to tomorrow', async ({
  page,
}) => {
  const requests: URL[] = [];
  page.on('request', (request) => {
    const url = new URL(request.url());
    if (url.pathname === '/v1/inventory/items') requests.push(url);
  });
  await page.goto('/app/borrowing?modal=sheet-new');
  const dialog = page.getByRole('dialog', { name: 'Nouvel emprunt' });
  await dialog.getByRole('button', { name: 'Emprunter en mon nom (Camille)' }).click();
  await expect(dialog.getByRole('button', { name: /Site/ })).toContainText('Strasbourg');
  await expect(dialog.getByRole('list', { name: 'Objets trouvés' })).toContainText('Visseuse');
  await expect
    .poll(() =>
      requests.some(
        (url) =>
          url.searchParams.get('site') === 'strasbourg' &&
          url.searchParams.get('sort') === 'recent_usage' &&
          url.searchParams.get('status') === 'available',
      ),
    )
    .toBe(true);
  await dialog.getByRole('button', { name: 'Ajouter', exact: true }).click();
  await dialog.getByRole('button', { name: 'Continuer', exact: true }).click();
  const due = dialog.getByLabel('Date de retour prévue', { exact: false });
  await expect(due).toHaveValue(/\d{4}-\d{2}-\d{2}T\d{2}:\d{2}/);
  const difference = await due.evaluate((input) => {
    const tomorrow = new Date();
    tomorrow.setDate(tomorrow.getDate() + 1);
    return Math.abs(new Date((input as HTMLInputElement).value).getTime() - tomorrow.getTime());
  });
  expect(difference).toBeLessThan(90_000);
});

test('inventory creation also preselects the member site', async ({ page }) => {
  await page.goto('/app/inventory?modal=item-new');
  const dialog = page.getByRole('dialog');
  await expect(dialog.getByRole('button', { name: /Site/ })).toContainText('Strasbourg');
  await dialog.getByRole('button', { name: /Site/ }).click();
  await page.getByRole('option', { name: 'Paris', exact: true }).click();
  await expect(dialog.getByRole('button', { name: /Site/ })).toContainText('Paris');
});
