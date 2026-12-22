import { expect, type Page, test } from '@playwright/test';

async function mockAPI(page: Page) {
  await page.route('**/v1/**', async (route) => {
    const path = new URL(route.request().url()).pathname;
    if (path === '/v1/auth/me') {
      return route.fulfill({
        json: {
          id: 'camille',
          display_name: 'Camille',
          locale: 'fr',
          email: '',
          permissions: ['events.event.read', 'events.event.create', 'members.member.read'],
          can_admin_mode: false,
        },
      });
    }
    if (path === '/v1/members/m1') {
      return route.fulfill({
        json: {
          id: 'm1',
          first_name: 'Camille',
          last_name: 'Martin',
          display_name: 'Camille Martin',
          locale: 'fr',
          status: 'active',
          poles: [],
          site_ids: [],
        },
      });
    }
    if (path === '/v1/public/settings') {
      return route.fulfill({
        json: {
          association_name: "L'Atelier",
          legal_name: "L'Atelier",
          sites: [],
          rna: '',
          siret: '',
          address: '',
          publication_director: '',
          host_name: '',
          host_address: '',
          host_phone: '',
          contact_email: '',
          contact_email_image: '/v1/public/settings/contact-email.svg',
          contact_email_alt: {
            fr: 'contact arobase atelier point example',
            en: 'contact at atelier dot example',
          },
        },
      });
    }
    if (path === '/v1/public/settings/contact-email.svg') {
      return route.fulfill({
        contentType: 'image/svg+xml',
        body: '<svg xmlns="http://www.w3.org/2000/svg" width="240" height="30"><path d="M2 5h220v20H2z"/></svg>',
      });
    }
    return route.fulfill({ json: { items: [] } });
  });
}

test.beforeEach(async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 1000 });
  await mockAPI(page);
});

test('clicking outside an edited form closes it and clears its URL state', async ({ page }) => {
  await page.goto('/app/events?modal=event-new');
  const dialog = page.getByRole('dialog', { name: 'Nouvel événement' });
  await expect(dialog).toBeVisible();
  await dialog.getByRole('textbox', { name: /^Titre/ }).fill('Mon brouillon');
  await expect(dialog).toBeVisible();
  await page.mouse.click(12, 400);
  await expect(dialog).toHaveCount(0);
  expect(new URL(page.url()).searchParams.has('modal')).toBe(false);
});

test('clicking outside the details closes it and clears its URL state', async ({ page }) => {
  await page.goto('/app/members?panel=member&id=m1');
  const panel = page.getByRole('dialog', { name: 'Camille Martin' });
  await expect(panel).toBeVisible();
  await page.mouse.click(12, 400);
  await expect(panel).toHaveCount(0);
  expect(new URL(page.url()).searchParams.has('panel')).toBe(false);
});

test('public pages show an accessible image instead of a plain email or mailto link', async ({
  page,
}) => {
  await page.goto('/');
  // Invalidate the public loader in the browser, where the API is mocked too.
  await Promise.all([
    page.waitForResponse((response) => response.url().endsWith('/v1/public/settings')),
    page.getByRole('combobox', { name: 'Langue' }).selectOption('en'),
  ]);
  for (const path of ['/', '/legal-notice', '/privacy']) {
    if (path !== '/') {
      await page.locator(`footer a[href="${path}"]`).click();
      await expect(page.locator('main h1')).toHaveText(
        path === '/legal-notice' ? 'Legal notice' : 'Privacy policy',
      );
    }
    // On the main page the address lives in the contact modal.
    if (path === '/') await page.locator('footer button').first().click();
    const image = page.locator(
      `${path === '/' ? '[role="dialog"]' : 'main'} img[src$="/contact-email.svg"]`,
    );
    await image.scrollIntoViewIfNeeded();
    await expect(image).toBeVisible();
    await expect(image).toHaveAttribute('alt', 'contact at atelier dot example');
    await expect
      .poll(() => image.evaluate((el) => (el as HTMLImageElement).naturalWidth))
      .toBeGreaterThan(0);
    await expect(page.locator('a[href^="mailto:"]')).toHaveCount(0);
    expect(await page.content()).not.toContain('contact@atelier.example');
    if (path === '/') await page.keyboard.press('Escape');
  }
});
