import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { currentSearch, renderWithRouter } from '../../test/router';
import { asset, category, effective, product, SELLER } from '../../test/salesFixtures';
import { chooseOption } from '../../test/ui';
import { ProductsPage } from './ProductsPage';

const B = '/v1/sales';
const box = (scope: HTMLElement, name: string | RegExp) =>
  within(scope).getByRole('textbox', { name });

describe('ProductsPage', () => {
  it('lists products and filters them', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}/products`]: page([product()]),
      [`GET ${B}/categories`]: page([category()]),
    });
    renderWithRouter(<ProductsPage />, { permissions: [Permissions.salesProductRead] });
    expect(await screen.findByRole('rowheader', { name: /T-shirt brodé/ })).toBeInTheDocument();
    expect(screen.getByText('12,50 €')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Nouveau produit' })).not.toBeInTheDocument();
    expect(screen.queryByRole('switch', { name: 'Corbeille' })).not.toBeInTheDocument();
    await user.type(screen.getByRole('searchbox', { name: 'Rechercher un produit' }), 'tsh');
    await chooseOption(user, 'Type', 'Prestation');
    await waitFor(() =>
      expect(
        api.calls.some((c) => c.query.get('q') === 'tsh' && c.query.get('kind') === 'service'),
      ).toBe(true),
    );
  });

  it('validates then creates a product with a task', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}/products`]: page([]),
      [`GET ${B}/categories`]: page([]),
      [`POST ${B}/products`]: product(),
    });
    const { router } = renderWithRouter(<ProductsPage />, {
      url: '/app/sales?modal=product&id=new',
      permissions: SELLER,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau produit' });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getAllByText('Ce champ est obligatoire.').length).toBeGreaterThan(0);
    await user.type(box(dialog, /Nom/), 'Découpe laser');
    await user.type(box(dialog, /Référence \(SKU\)/), 'lsr-1');
    await user.type(box(dialog, /Prix de vente/), '30');
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter une tâche' }));
    await user.type(box(dialog, 'Tâche 1'), 'Préparer le fichier');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${B}/products`)).toHaveLength(1));
    expect(api.find(`POST ${B}/products`)[0]?.body).toMatchObject({
      name: 'Découpe laser',
      sku: 'LSR-1',
      price_cents: 3000,
      vat_rate_bp: 2000,
      kind: 'good',
      tasks: [{ name: 'Préparer le fichier', mode: 'per_order' }],
    });
    // The server keeps the place in the tree when none is sent.
    expect(api.find(`POST ${B}/products`)[0]?.body).not.toHaveProperty('position');
    await waitFor(() => expect(currentSearch(router)).not.toContain('modal'));
  });

  it('edits a product with variants and shows server field errors', async () => {
    const user = userEvent.setup();
    let fail = true;
    const api = mockApi({
      [`GET ${B}/products`]: page([product()]),
      [`GET ${B}/categories`]: page([category()]),
      [`GET ${B}/categories/C1/effective`]: effective(),
      [`GET ${B}/products/P1`]: product(),
      [`GET ${B}/products/P1/assets`]: page([asset()]),
      [`PUT ${B}/products/P1`]: () =>
        fail
          ? problem(422, 'validation_failed', {
              fields: { 'variants[0].sku': 'format', category_id: 'self_required' },
            })
          : product(),
    });
    renderWithRouter(<ProductsPage />, {
      url: '/app/sales?modal=product&id=P1',
      permissions: SELLER,
    });
    const dialog = await screen.findByRole('dialog', { name: 'T-shirt brodé' });
    const cell = (name: RegExp) => within(dialog).findByRole('button', { name });
    await cell(/^S : 12,50\s€$/);
    expect(await within(dialog).findByRole('rowheader', { name: 'logo.dst' })).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(await within(dialog).findByText(/ne peut pas contenir l'article/)).toBeInTheDocument();
    await user.click(await cell(/^S : 12,50\s€, À corriger$/));
    expect(within(dialog).getByText(/Référence invalide : majuscules/)).toBeInTheDocument();
    expect(box(dialog, 'Référence du couple')).toHaveValue('TS-01-S');
    fail = false;
    // A size that does not exist yet, with its own cost and price.
    await user.click(await cell(/^S :/));
    await user.type(box(dialog, 'Ajouter : Taille'), 'XXXL{Enter}');
    await user.click(await cell(/^XXXL : n'existe pas$/));
    await user.click(within(dialog).getByRole('button', { name: 'Créer 1 couple absent' }));
    await user.type(box(dialog, 'Coût HT (€)'), '10,07');
    await user.click(
      within(dialog)
        .getAllByRole('button', { name: /Prix de vente$/ })
        .at(-1) as HTMLElement,
    );
    await user.click(await screen.findByRole('option', { name: 'Coût + pourcentage' }));
    await user.type(box(dialog, /Pourcentage ajouté/), '50');
    await cell(/^XXXL : 15,11\s€, coût ou prix propre$/);
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PUT ${B}/products/P1`)).toHaveLength(2));
    expect(api.find(`PUT ${B}/products/P1`)[1]?.body).toMatchObject({
      variant_axes: ['size'],
      attribute_options: { size: ['S', 'M', 'XXXL'] },
      attributes: { material: 'Coton' },
      variants: [
        { sku: 'TS-01-S', values: { size: 'S' }, pricing: { mode: 'inherit' } },
        {
          sku: 'TS-01-XXXL',
          values: { size: 'XXXL' },
          cost_cents: 1007,
          pricing: { mode: 'percent', value: 5000 },
        },
      ],
    });
  });

  it('shows read-only details without the update right', async () => {
    mockApi({
      [`GET ${B}/products`]: page([product()]),
      [`GET ${B}/categories`]: page([category()]),
      [`GET ${B}/categories/C1/effective`]: effective(),
      [`GET ${B}/products/P1`]: product({ tasks: [{ name: 'Broder', mode: 'per_unit' }] }),
    });
    renderWithRouter(<ProductsPage />, {
      url: '/app/sales?modal=product&id=P1',
      permissions: [Permissions.salesProductRead],
    });
    const dialog = await screen.findByRole('dialog', { name: 'T-shirt brodé' });
    expect(within(dialog).getByText('Broder — Une fois par unité')).toBeInTheDocument();
    expect(within(dialog).queryByRole('button', { name: 'Enregistrer' })).not.toBeInTheDocument();
  });

  it('applies a bulk action and deletes a product', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}/products`]: page([product(), product({ id: 'P2', name: 'Mug', sku: 'MUG' })]),
      [`GET ${B}/categories`]: page([category()]),
      [`POST ${B}/products/bulk`]: {
        results: [
          { id: 'P1', ok: true },
          { id: 'P2', ok: false, code: 'product_in_bundle' },
        ],
      },
      [`DELETE ${B}/products/P1`]: noContent(),
    });
    renderWithRouter(<ProductsPage />, { permissions: SELLER });
    await screen.findByRole('rowheader', { name: /Mug/ });
    for (const box of screen.getAllByRole('checkbox', { name: /Sélectionner/ }).slice(-2)) {
      await user.click(box);
    }
    await user.click(screen.getByRole('button', { name: 'Supprimer' }));
    const dialog = await screen.findByRole('dialog', { name: 'Supprimer' });
    await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
    expect(await within(dialog).findByText(/Ce produit entre dans un lot/)).toBeInTheDocument();
    expect(api.find(`POST ${B}/products/bulk`)[0]?.body).toEqual({
      ids: ['P1', 'P2'],
      action: 'delete',
    });
  });

  it('checks then imports a CSV file', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}/products`]: page([]),
      [`GET ${B}/categories`]: page([]),
      [`POST ${B}/products/import`]: (c: { query: URLSearchParams }) =>
        c.query.get('dry_run')
          ? { dry_run: true, valid: 2, errors: [] }
          : {
              dry_run: false,
              valid: 2,
              errors: [],
              lines: [
                { line: 2, id: 'P1', status: 'created' },
                { line: 3, id: 'P2', status: 'updated' },
              ],
            },
    });
    renderWithRouter(<ProductsPage />, { url: '/app/sales?modal=import', permissions: SELLER });
    const dialog = await screen.findByRole('dialog', { name: 'Importer des produits' });
    const input = dialog.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input, new File(['sku,name,price\n'], 'p.csv', { type: 'text/csv' }));
    await user.click(within(dialog).getByRole('button', { name: 'Vérifier' }));
    expect(await within(dialog).findByText(/2 lignes valides/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Importer 2 lignes' }));
    expect(await within(dialog).findByText('1 produit créé, 1 mis à jour.')).toBeInTheDocument();
    expect(api.find(`POST ${B}/products/import`)).toHaveLength(2);
  });
});
