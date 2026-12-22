import { expect, test } from '@playwright/test';

test('the whole row of a dashboard card opens the project', async ({ page }) => {
  const project = {
    id: 'p1',
    version: 1,
    site_id: 'paris',
    name: 'Robot danseur',
    status: 'in_progress',
    tags: ['robotique'],
    member_ids: [],
    owner_id: 'camille',
    capabilities: {},
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  };
  await page.route('**/v1/**', (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path === '/v1/auth/me') {
      return route.fulfill({
        json: {
          id: 'camille',
          display_name: 'Camille',
          locale: 'fr',
          email: '',
          permissions: ['projects.project.read'],
          can_admin_mode: false,
        },
      });
    }
    if (path === '/v1/projects') return route.fulfill({ json: { items: [project] } });
    return route.fulfill({ json: { items: [] } });
  });
  await page.goto('/app');
  const row = page.getByRole('listitem').filter({ hasText: 'Robot danseur' });
  await expect(row).toBeVisible();
  const box = await row.boundingBox();
  if (!box) throw new Error('row not visible');
  // Bottom right corner, far from the name.
  await page.mouse.click(box.x + box.width - 6, box.y + box.height - 6);
  await expect(page).toHaveURL(/\/app\/projects\?panel=project&id=p1/);
});
