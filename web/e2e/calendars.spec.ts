import { expect, type Page, test } from '@playwright/test';

/** Deterministic API responses: the calendar is real, including its layout and responsive views. */
async function mockCalendarAPI(page: Page) {
  await page.route('**/v1/**', async (route) => {
    const url = new URL(route.request().url());
    if (url.pathname === '/v1/auth/me') {
      await route.fulfill({
        json: {
          id: 'calendar-reader',
          display_name: 'Camille',
          email: '',
          locale: 'fr',
          permissions: ['events.event.read'],
          can_admin_mode: false,
        },
      });
      return;
    }
    if (url.pathname.endsWith('/events') || url.pathname.endsWith('/occurrences')) {
      const last = new Date(Date.parse(url.searchParams.get('to') ?? '') - 1);
      const day = new Intl.DateTimeFormat('en-CA', { timeZone: 'Europe/Paris' }).format(last);
      const offset =
        new Intl.DateTimeFormat('en', { timeZone: 'Europe/Paris', timeZoneName: 'longOffset' })
          .formatToParts(last)
          .find((p) => p.type === 'timeZoneName')
          ?.value.replace('GMT', '') ?? '+01:00';
      const base = {
        description: 'Une soirée pour fabriquer ensemble.',
        all_day: false,
        site_id: 'paris',
        location: 'Salle A',
        external_guests_allowed: false,
        timezone: 'Europe/Paris',
        visibility: 'public',
        item_ids: [],
        recurring: false,
        created_by: 'other',
        busy: false,
      };
      const event = (id: string, title: string, start: string, end: string) => ({
        ...base,
        id,
        event_id: id,
        title,
        starts_at: `${day}T${start}${offset}`,
        ends_at: `${day}T${end}${offset}`,
      });
      await route.fulfill({
        json: {
          items: [
            event('night', 'Atelier de nuit', '01:00:00', '02:30:00'),
            event('late', 'Dernier créneau', '23:00:00', '23:59:59'),
            { ...event('busy', 'Titre confidentiel', '10:00:00', '11:00:00'), busy: true },
          ],
        },
      });
      return;
    }
    await route.fulfill({ json: { items: [] } });
  });
}

/** The landing page mounts its full calendar only once the disclosure is opened. */
async function openLandingCalendar(page: Page) {
  await page.getByText("J'ouvre le calendrier complet").click();
}

async function expectPageScrolling(page: Page) {
  const containers = page.locator('.sx__calendar-wrapper, .sx__view-container, .sx__list-wrapper');
  expect(
    await containers.evaluateAll((elements) =>
      elements.every((element) => element.scrollHeight <= element.clientHeight + 1),
    ),
  ).toBe(true);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
}

for (const path of ['/', '/events', '/app/events']) {
  test(`${path} shows a full day without a nested scrollbar, including on phones`, async ({
    page,
  }) => {
    await page.setViewportSize({ width: 1440, height: 1000 });
    await mockCalendarAPI(page);
    await page.goto(path);
    if (path === '/') await openLandingCalendar(page);
    const grid = page.locator('.sx__week-grid');
    await expect(grid.getByText('Atelier de nuit', { exact: true })).toBeVisible();
    await expect(grid.getByText('Dernier créneau', { exact: true })).toBeVisible();
    await expect(page.getByText('Titre confidentiel', { exact: true })).toHaveCount(0);
    await expectPageScrolling(page);
    expect((await grid.boundingBox())?.height).toBeCloseTo(720, 0);

    await page.setViewportSize({ width: 390, height: 844 });
    await expect(page.locator('.sx__calendar-wrapper')).toHaveClass(/is-day-view/);
    await expect(grid.getByText('Dernier créneau', { exact: true })).toBeVisible();
    await expectPageScrolling(page);
    await page.evaluate(() => {
      document.documentElement.dataset.theme = 'dark';
    });
    await expectPageScrolling(page);
  });
}

test('landing calendar advances five days and only opens public details', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 1000 });
  await mockCalendarAPI(page);
  await page.goto('/');
  await openLandingCalendar(page);
  await expect(page.locator('.sx__week-grid')).toBeVisible();
  const request = page.waitForRequest((r) => r.url().includes('/v1/public/events'));
  await page.getByRole('button', { name: 'Période suivante', exact: true }).click();
  const url = new URL((await request).url());
  const length =
    Date.parse(url.searchParams.get('to') ?? '') - Date.parse(url.searchParams.get('from') ?? '');
  expect(length / 3_600_000).toBeGreaterThanOrEqual(119);
  expect(length / 3_600_000).toBeLessThanOrEqual(121);
  await page.locator('.sx__time-grid-event').filter({ hasText: 'Réservé' }).click();
  await expect(page.getByRole('dialog')).toHaveCount(0);
  await page.locator('.sx__time-grid-event').filter({ hasText: 'Atelier de nuit' }).click();
  await expect(page.getByRole('dialog', { name: 'Atelier de nuit' })).toBeVisible();
  await expect(
    page.getByRole('dialog').getByText('Une soirée pour fabriquer ensemble.'),
  ).toBeVisible();
});

test('month and list views expand with their content in the dark theme', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 1000 });
  await mockCalendarAPI(page);
  await page.goto('/events');
  await expect(page.locator('.sx__week-grid')).toBeVisible();
  await page.getByRole('button', { name: 'Thème sombre', exact: true }).click();
  await expect(page.locator('.sx__calendar-wrapper')).toHaveClass(/is-dark/);
  for (const [label, selector] of [
    ['Mois', '.sx__month-grid-wrapper'],
    ['Liste', '.sx__list-wrapper'],
  ] as const) {
    await page.locator('.sx__view-selection-selected-item').click();
    await page.getByRole('button', { name: `Sélectionner la vue ${label}`, exact: true }).click();
    await expect(
      page.locator(selector).getByText('Dernier créneau', { exact: true }),
    ).toBeVisible();
    await expectPageScrolling(page);
  }
});
