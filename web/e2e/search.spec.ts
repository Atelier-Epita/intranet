import { expect, test } from '@playwright/test';
import { mockApi } from './fixtures';

const results = [
  { type: 'item', id: 'i1', title: 'Fer à souder', subtitle: 'Atelier', url: '/app/inventory/i1' },
  { type: 'event', id: 'e1', title: 'Soirée soudure', url: '/app/events/e1' },
];

let requests: URL[];

test.beforeEach(async ({ page }) => {
  requests = await mockApi(page, {
    permissions: ['inventory.item.read', 'events.event.read'],
    routes: { '/v1/search': { items: results } },
  });
  await page.goto('/app');
});

test('typing lists the results by type and the keyboard opens the first one', async ({ page }) => {
  const search = page.getByRole('combobox', { name: "Rechercher dans l'intranet" });
  await search.fill('sou');
  const list = page.getByRole('listbox', { name: 'Résultats de recherche' });
  await expect(list.getByRole('group', { name: 'Objets' })).toContainText('Fer à souder');
  await expect(list.getByRole('group', { name: 'Événements' })).toContainText('Soirée soudure');
  expect(requests.some((url) => url.searchParams.get('q') === 'sou')).toBe(true);
  await search.press('ArrowDown');
  await search.press('Enter');
  await expect(page).toHaveURL(
    (url) =>
      url.pathname === '/app/inventory' &&
      url.searchParams.get('panel') === 'item' &&
      url.searchParams.get('id') === 'i1',
  );
});

test('Enter opens the full results page where the type filters narrow the search', async ({
  page,
}) => {
  await page.getByRole('combobox', { name: "Rechercher dans l'intranet" }).fill('sou');
  await page.keyboard.press('Enter');
  await expect(page).toHaveURL(
    (url) => url.pathname === '/app/search' && url.searchParams.get('q') === 'sou',
  );
  const list = page.getByRole('list', { name: 'Résultats de recherche' });
  await expect(list.getByRole('link')).toHaveCount(2);
  await page.locator('fieldset label', { hasText: 'Objets' }).click();
  await page.getByRole('button', { name: 'Rechercher', exact: true }).click();
  await expect(page).toHaveURL((url) => url.searchParams.get('types') === 'item');
  await expect
    .poll(() =>
      requests.some(
        (url) => url.pathname === '/v1/search' && url.searchParams.get('types') === 'item',
      ),
    )
    .toBe(true);
});
