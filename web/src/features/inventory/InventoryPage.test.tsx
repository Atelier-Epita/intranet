import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { setAdminMode } from '../../api/adminMode';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { sites } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { item, location, stubObjectUrls } from '../../test/stockFixtures';
import { chooseOption } from '../../test/ui';
import { InventoryPage } from './InventoryPage';
import { IMPORT_COLUMNS } from './importColumns';

afterEach(() => {
  setAdminMode(false);
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const B = '/v1/inventory';
const base = {
  'GET /v1/authz/settings/sites': page(sites),
  [`GET ${B}/locations`]: (c: { query: URLSearchParams }) =>
    c.query.get('parent') === 'root' ? page([location()]) : page([]),
};
const all = [
  Permissions.inventoryRead,
  Permissions.inventoryCreate,
  Permissions.inventoryUpdate,
  Permissions.inventoryDelete,
  Permissions.inventoryReadAll,
  Permissions.locationRead,
];

describe('InventoryPage', () => {
  it('lists items with badges, paginates and hides actions without permission', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${B}/items`]: (c: { query: URLSearchParams }) =>
        c.query.get('cursor')
          ? page([
              item({ id: 'i2', name: 'Fil PLA', kind: 'consumable', unit: 'g', quantity: 250 }),
            ])
          : page([item({ deleted_at: '2026-10-01T00:00:00Z', low_stock: true })], 'c2'),
    });
    renderWithRouter(<InventoryPage />, {
      url: '/app/inventory',
      permissions: [Permissions.inventoryRead],
    });
    const table = await screen.findByRole('grid', { name: 'Inventaire' });
    expect(await within(table).findByRole('rowheader', { name: /Perceuse/ })).toBeInTheDocument();
    expect(within(table).getByText('Supprimé')).toBeInTheDocument();
    expect(within(table).getByText('Stock bas')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Nouvel objet' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Emplacements' })).not.toBeInTheDocument();
    expect(within(table).queryByRole('checkbox')).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /Page suivante/ }));
    expect(await within(table).findByRole('gridcell', { name: '250 g' })).toBeInTheDocument();
    expect(api.find(`GET ${B}/items`).at(-1)?.query.get('cursor')).toBe('c2');
  });

  it('debounces the search and applies every filter including the location subtree', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...base, [`GET ${B}/items`]: page([item()]) });
    renderWithRouter(<InventoryPage initial={{ site: 'paris' }} />, { permissions: all });
    await screen.findByRole('rowheader', { name: /Perceuse/ });
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'perc' } });
    await waitFor(() => expect(api.find(`GET ${B}/items`).at(-1)?.query.get('q')).toBe('perc'));
    await chooseOption(user, 'Type', 'Outil');
    await chooseOption(user, 'Statut', 'Perdu');
    await user.click(screen.getByRole('button', { name: 'Plus de filtres' }));
    await user.type(screen.getByRole('textbox', { name: 'Catégorie' }), 'Bois ');
    await user.click(screen.getByRole('checkbox', { name: 'Stock bas uniquement' }));
    await user.click(screen.getByRole('checkbox', { name: 'Inclure les objets supprimés' }));
    await chooseOption(user, 'Niveau 1', 'Salle A');
    await waitFor(() => {
      const q = api.find(`GET ${B}/items`).at(-1)?.query;
      expect(Object.fromEntries(q ?? [])).toMatchObject({
        site: 'paris',
        kind: 'tool',
        status: 'lost',
        category: 'Bois',
        low_stock: 'true',
        include_deleted: 'true',
        location: 'l1',
      });
    });
    await user.click(screen.getByRole('button', { name: 'Réinitialiser les filtres' }));
    await waitFor(() =>
      expect(Object.fromEntries(api.find(`GET ${B}/items`).at(-1)?.query ?? [])).toEqual({
        limit: '25',
      }),
    );
  });

  it('exports items or consumables with the filters and reports errors', async () => {
    const user = userEvent.setup();
    stubObjectUrls();
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    let fail = false;
    const api = mockApi({
      ...base,
      [`GET ${B}/items`]: page([item()]),
      [`GET ${B}/items/export.csv`]: () =>
        fail ? problem(413, 'export_too_large') : new Response('a,b', { status: 200 }),
      [`GET ${B}/consumables/export.csv`]: () => new Response('a,b', { status: 200 }),
    });
    renderWithRouter(<InventoryPage initial={{ site: 'paris' }} />, { permissions: all });
    await screen.findByRole('rowheader', { name: /Perceuse/ });
    await user.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    await waitFor(() => expect(api.find(`GET ${B}/items/export.csv`)).toHaveLength(1));
    expect(api.find(`GET ${B}/items/export.csv`)[0]?.query.get('site')).toBe('paris');
    await chooseOption(user, 'Type', 'Consommable');
    await user.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    await waitFor(() => expect(api.find(`GET ${B}/consumables/export.csv`)).toHaveLength(1));
    await chooseOption(user, 'Type', 'Outil');
    fail = true;
    await user.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    expect(await screen.findByText(/trop volumineux|Export/)).toBeInTheDocument();
  });

  it('validates a CSV with a dry run, lists line errors, then imports', async () => {
    const user = userEvent.setup();
    let call = 0;
    const api = mockApi({
      ...base,
      [`GET ${B}/items`]: page([item()]),
      [`POST ${B}/consumables/import`]: () => {
        call += 1;
        if (call === 1) {
          return problem(422, 'validation_failed', {
            dry_run: true,
            valid: 0,
            errors: [{ line: 3, column: 'unit', message: 'required' }],
          });
        }
        if (call === 2) return { dry_run: true, valid: 2 };
        return {
          dry_run: false,
          valid: 2,
          lines: [
            { line: 2, status: 'created' },
            { line: 3, status: 'exists' },
          ],
        };
      },
    });
    const { router } = renderWithRouter(<InventoryPage />, {
      url: '/app/inventory',
      permissions: all,
    });
    await user.click(await screen.findByRole('button', { name: 'Importer (CSV)' }));
    const dialog = await screen.findByRole('dialog', { name: 'Import CSV' });
    expect(currentSearch(router)).toBe('?modal=import');
    await chooseOption(user, 'Données à importer', 'Consommables', dialog);
    await user.click(within(dialog).getByText('Format attendu'));
    expect(within(dialog).getByText(IMPORT_COLUMNS.consumables[0] ?? '')).toBeInTheDocument();
    const input = dialog.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input, new File(['a,b'], 'stock.csv', { type: 'text/csv' }));
    await user.click(within(dialog).getByRole('button', { name: 'Valider le fichier' }));
    const errors = await within(dialog).findByRole('grid', { name: 'Erreurs du fichier' });
    expect(within(errors).getByText('unit')).toBeInTheDocument();
    expect(within(dialog).getByText("1 erreur : rien n'a été importé.")).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Valider le fichier' }));
    expect(
      await within(dialog).findByText('2 lignes valides, prêtes à être importées.'),
    ).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Importer 2 lignes' }));
    expect(await within(dialog).findByText('1 création, 1 déjà existant(s).')).toBeInTheDocument();
    expect(api.find(`POST ${B}/consumables/import`).map((c) => c.query.get('dry_run'))).toEqual([
      'true',
      'true',
      null,
    ]);
  });

  it('runs bulk actions and reports per-item failures', async () => {
    const user = userEvent.setup();
    setAdminMode(true);
    const api = mockApi({
      ...base,
      [`GET ${B}/items`]: page([item(), item({ id: 'i2', name: 'Scie' })]),
      [`POST ${B}/items/bulk`]: (c: { body: { action: string } }) =>
        c.body.action === 'status'
          ? {
              results: [
                { id: 'i1', ok: true },
                { id: 'i2', ok: false, error: 'item_deleted' },
              ],
            }
          : {
              results: [
                { id: 'i1', ok: true },
                { id: 'i2', ok: true },
              ],
            },
    });
    renderWithRouter(<InventoryPage />, { permissions: all });
    const table = await screen.findByRole('grid', { name: 'Inventaire' });
    await within(table).findByRole('rowheader', { name: /Scie/ });
    const boxes = within(table).getAllByRole('checkbox');
    await user.click(boxes[0] as HTMLElement);
    expect(await screen.findByText('2 éléments sélectionnés')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Changer le statut' }));
    let dialog = await screen.findByRole('dialog', { name: 'Changer le statut' });
    await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
    expect(await within(dialog).findByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await chooseOption(user, 'Statut', 'Perdu', dialog);
    await user.type(within(dialog).getByRole('textbox', { name: /Motif/ }), 'Inventaire');
    await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
    expect(await within(dialog).findByText(/1 échec/)).toBeInTheDocument();
    expect(api.find(`POST ${B}/items/bulk`)[0]?.body).toEqual({
      ids: ['i1', 'i2'],
      action: 'status',
      status: 'lost',
      reason: 'Inventaire',
    });
    await user.click(within(dialog).getByRole('button', { name: 'Annuler' }));

    await user.click(screen.getByRole('button', { name: 'Supprimer' }));
    dialog = await screen.findByRole('dialog', { name: 'Supprimer' });
    await user.click(within(dialog).getByRole('checkbox', { name: /définitivement/ }));
    await user.click(within(dialog).getByRole('button', { name: 'Appliquer' }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/items/bulk`)[1]?.body).toMatchObject({
        action: 'delete',
        force: true,
      }),
    );
    await waitFor(() =>
      expect(screen.queryByText('2 éléments sélectionnés')).not.toBeInTheDocument(),
    );
  });

  it('opens the item slide-out from a row and deletes from the row menu', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${B}/items`]: page([item()]),
      [`GET ${B}/items/i1`]: item(),
      [`DELETE ${B}/items/i1`]: item({ deleted_at: '2026-10-01T00:00:00Z' }),
    });
    const { router } = renderWithRouter(<InventoryPage />, {
      url: '/app/inventory',
      permissions: all,
    });
    await user.click(await screen.findByRole('rowheader', { name: /Perceuse/ }));
    expect(await screen.findByRole('dialog', { name: 'Perceuse' })).toBeInTheDocument();
    expect(currentSearch(router)).toBe('?panel=item&id=i1');
    await user.keyboard('{Escape}');
    await waitFor(() => expect(currentSearch(router)).toBe(''));
    await user.click(screen.getByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: 'Supprimer « Perceuse » ?' });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find(`DELETE ${B}/items/i1`)).toHaveLength(1));
  });
});
