import { expect, test } from '@playwright/test';
import { mockApi } from './fixtures';

const S = '/v1/sales';
const at = { created_by: 'camille', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01' };
const attributes = [
  { key: 'colour', label: 'Couleur', type: 'enum', required: true, variant: true },
  { key: 'size', label: 'Taille', type: 'enum', required: true, variant: true },
].map((a, i) => ({
  ...a,
  options: i === 0 ? ['Blanc', 'Marine', 'Rouge'] : ['S', 'M', 'L', 'XL', 'XXL', 'XXXL'],
}));
const category = {
  ...at,
  id: 'C1',
  version: 1,
  position: 0,
  name: 'Textile',
  description: '',
  parent_id: '',
  attributes,
  option_groups: [],
  fields: [],
  defaults: { pricing: { mode: 'percent', value: 5000 }, cost_vat_rate_bp: 2000, unit: 'pièce' },
};

test('prices the couples of an article from its category', async ({ page }) => {
  await mockApi(page, {
    permissions: [
      'sales.product.read',
      'sales.product.create',
      'sales.product.update',
      'sales.product.delete',
    ],
    routes: {
      [`${S}/categories`]: { items: [category] },
      [`${S}/categories/C1/effective`]: { ...category },
    },
  });
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto('/app/sales?modal=product&id=new&parent=C1');
  const form = page.getByRole('dialog', { name: 'Nouveau produit' });
  await form.getByRole('textbox', { name: 'Nom' }).fill('Sweat');
  await form.getByRole('textbox', { name: /SKU/ }).fill('SWEAT');
  await form.getByRole('textbox', { name: /Coût fournisseur/ }).fill('9,78');
  await expect(form.getByText('Coût total : 11,74 €. Prix de vente : 17,61 € HT.')).toBeVisible();

  await form.getByRole('button', { name: 'Créer les 18 couples' }).click();
  await form.getByRole('button', { name: 'XXXL', exact: true }).click();
  await expect(form.getByText('3 couples sélectionnés')).toBeVisible();
  await form.getByRole('textbox', { name: 'Coût HT (€)' }).fill('10,07');
  await expect(form.getByRole('button', { name: /^Blanc \/ XXXL : 18,12/ })).toBeVisible();
  await form.getByRole('button', { name: 'Désélectionner' }).click();
  await form.getByRole('button', { name: /^Rouge \/ XXXL/ }).click();
  await form.getByRole('button', { name: 'Retirer 1 couple' }).click();
  await expect(form.getByRole('button', { name: "Rouge / XXXL : n'existe pas" })).toBeVisible();

  // The grid scrolls inside the window, never the page.
  await page.setViewportSize({ width: 390, height: 800 });
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
  expect(overflow).toBeLessThanOrEqual(0);
});
