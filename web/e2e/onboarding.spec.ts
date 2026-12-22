import { expect, test } from '@playwright/test';
import { mockApi } from './fixtures';

test('a new member fills the onboarding form before reaching the intranet', async ({
  page,
}, testInfo) => {
  const profile = {
    id: 'camille',
    first_name: 'Camille',
    last_name: 'Roux',
    display_name: 'Camille',
  };
  await mockApi(page, {
    permissions: [],
    routes: {
      '/v1/members/me': { ...profile, onboarding_required: true, private: {} },
      '/v1/members/me/onboarding': profile,
      '/v1/discord/config': { enabled: false },
    },
  });
  await page.goto('/app');
  await expect(page.getByRole('heading', { name: "Bienvenue à l'Atelier" })).toBeVisible();
  await expect(page.getByRole('navigation')).toHaveCount(0);
  await expect(page.getByRole('combobox', { name: "Rechercher dans l'intranet" })).toHaveCount(0);
  await page.screenshot({ path: testInfo.outputPath('onboarding.png'), fullPage: true });
  await page.getByLabel('E-mail personnel').fill('camille@example.org');
  await page.getByLabel('Téléphone').fill('0102030405');
  await page.getByRole('button', { name: 'Terminer' }).click();
  await expect(page.getByRole('heading', { name: "Bienvenue à l'Atelier" })).toBeHidden();
  await expect(page.getByRole('navigation', { name: 'Modules' })).toBeVisible();
});
