import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { toast } from '../../components/toast';
import { saveDownload } from '../../lib/download';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { category, product, SELLER } from '../../test/salesFixtures';
import { chooseOption, pickAsync } from '../../test/ui';
import { ProductsPage } from './ProductsPage';
import { SalesLayout } from './SalesLayout';

vi.mock('../../lib/download', () => ({ saveDownload: vi.fn() }));
vi.mock('../../components/toast', () => ({ toast: { success: vi.fn(), error: vi.fn() } }));
vi.setConfig({ testTimeout: 90_000 });

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const B = '/v1/sales';
const ITEM = '01JABCDEFGHJKMNPQRSTVWXYZ0';
const SUPPLIER = '01JABCDEFGHJKMNPQRSTVWXYZ1';

describe('ProductsPage actions', () => {
  it('exports, moves products to a category and restores from the trash', async () => {
    const user = userEvent.setup();
    const deleted = product({ id: 'P3', name: 'Ancien', deleted_at: '2026-01-01T00:00:00Z' });
    const api = mockApi({
      [`GET ${B}/products`]: (c: { query: URLSearchParams }) =>
        page(c.query.get('deleted') ? [deleted] : [product()]),
      [`GET ${B}/categories`]: page([category()]),
      [`GET ${B}/products/export.csv`]: new Response('sku\n'),
      [`POST ${B}/products/bulk`]: { results: [{ id: 'P1', ok: true }] },
      [`POST ${B}/products/P3/restore`]: product(),
    });
    renderWithRouter(<ProductsPage />, { permissions: SELLER });
    await screen.findByRole('rowheader', { name: /T-shirt/ });
    await user.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    await waitFor(() => expect(saveDownload).toHaveBeenCalled());

    await user.click(
      screen.getAllByRole('checkbox', { name: /Sélectionner/ }).at(-1) as HTMLElement,
    );
    await user.click(screen.getByRole('button', { name: 'Changer de catégorie' }));
    const dialog = await screen.findByRole('dialog', { name: 'Changer de catégorie' });
    await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await chooseOption(user, 'Catégorie', 'Sans catégorie', dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
    await waitFor(() => expect(api.find(`POST ${B}/products/bulk`)).toHaveLength(1));
    expect(api.find(`POST ${B}/products/bulk`)[0]?.body).toEqual({
      ids: ['P1'],
      action: 'set_category',
      category_id: '',
    });

    await user.click(screen.getByRole('switch', { name: 'Corbeille' }));
    const row = (await screen.findByRole('rowheader', { name: /Ancien/ })).closest(
      'tr',
    ) as HTMLElement;
    await user.click(within(row).getByRole('button', { name: /Actions/ }));
    await user.click(await screen.findByRole('menuitem', { name: 'Restaurer' }));
    const restore = await screen.findByRole('dialog', { name: /Restaurer « Ancien »/ });
    await user.click(within(restore).getByRole('button', { name: 'Restaurer' }));
    await waitFor(() => expect(api.find(`POST ${B}/products/P3/restore`)).toHaveLength(1));
  });

  it('reports export failures and import line errors', async () => {
    const user = userEvent.setup();
    mockApi({
      [`GET ${B}/products`]: page([]),
      [`GET ${B}/categories`]: page([]),
      [`GET ${B}/products/export.csv`]: problem(503, 'service_unavailable'),
      [`POST ${B}/products/import`]: new Response(
        JSON.stringify({
          dry_run: true,
          valid: 0,
          errors: [{ line: 3, column: 'sku', message: 'duplicate_in_file' }],
        }),
        { status: 422 },
      ),
    });
    renderWithRouter(<ProductsPage />, { url: '/app/sales?modal=import', permissions: SELLER });
    const dialog = await screen.findByRole('dialog', { name: 'Importer des produits' });
    const input = dialog.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input, new File(['x'], 'p.csv', { type: 'text/csv' }));
    await user.click(within(dialog).getByRole('button', { name: 'Vérifier' }));
    expect(
      await within(dialog).findByText('Cette référence apparaît plusieurs fois dans le fichier.'),
    ).toBeInTheDocument();
    expect(within(dialog).getByText(/1 erreur/)).toBeInTheDocument();
    await user.click(
      within(dialog).getAllByRole('button', { name: 'Fermer' }).at(-1) as HTMLElement,
    );
    await user.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    await waitFor(() =>
      expect(toast.error).toHaveBeenCalledWith(expect.stringMatching(/indisponible/)),
    );
  });

  it('builds a bundle and links a supplier and a stock item', async () => {
    const user = userEvent.setup();
    const mug = product({ id: 'P2', name: 'Mug', sku: 'MUG', variants: [], variant_axes: [] });
    const api = mockApi({
      [`GET ${B}/products`]: page([mug]),
      [`GET ${B}/categories`]: page([]),
      [`GET ${B}/products/P2`]: mug,
      [`POST ${B}/products`]: product(),
      'GET /v1/finance/suppliers': page([{ id: SUPPLIER, name: 'Textiles SA', kind: 'company' }]),
      'GET /v1/inventory/items': page([{ id: ITEM, name: 'Mug blanc', short_code: 'MB1' }]),
    });
    renderWithRouter(<ProductsPage />, {
      url: '/app/sales?modal=product&id=new',
      permissions: [...SELLER, Permissions.supplierRead, Permissions.inventoryRead],
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau produit' });
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Coffret');
    await user.type(within(dialog).getByRole('textbox', { name: /Prix de vente/ }), '20');
    await pickAsync(user, 'Fournisseur', 'tex', /Textiles SA/, dialog);
    await user.type(within(dialog).getByRole('textbox', { name: 'Référence fournisseur' }), 'R-1');
    await pickAsync(user, 'Article de stock', 'mug', /Mug blanc/, dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter un produit au lot' }));
    await pickAsync(user, 'Produit 1', 'mug', /^Mug/, dialog);
    await user.clear(within(dialog).getByRole('textbox', { name: 'Quantité' }));
    await user.type(within(dialog).getByRole('textbox', { name: 'Quantité' }), '2');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${B}/products`)).toHaveLength(1));
    expect(api.find(`POST ${B}/products`)[0]?.body).toMatchObject({
      name: 'Coffret',
      supplier_id: SUPPLIER,
      supplier_ref: 'R-1',
      inventory_item_id: ITEM,
      components: [{ product_id: 'P2', quantity: 2 }],
    });
  });
});

describe('SalesLayout', () => {
  it('shows the catalogue sections', async () => {
    renderWithRouter(<SalesLayout />, { permissions: [Permissions.salesProductRead] });
    const nav = await screen.findByRole('navigation', { name: 'Sections des ventes' });
    expect(within(nav).getByRole('link', { name: 'Produits' })).toBeInTheDocument();
    expect(within(nav).getByRole('link', { name: 'Catégories' })).toBeInTheDocument();
  });
});
