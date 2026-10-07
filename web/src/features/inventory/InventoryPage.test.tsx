import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { sites } from '../../test/fixtures';
import { item, location, stubObjectUrls } from '../../test/stockFixtures';
import { IMPORT_COLUMNS } from './InventoryImportPanel';
import { InventoryPage } from './InventoryPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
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
  it('lists items with badges and paginates; hides actions without permission', async () => {
    const api = mockApi({
      ...base,
      [`GET ${B}/items`]: (c: { query: URLSearchParams }) =>
        c.query.get('cursor')
          ? page([
              item({ id: 'i2', name: 'Fil PLA', kind: 'consumable', unit: 'g', quantity: 250 }),
            ])
          : page([item({ deleted_at: '2026-10-01T00:00:00Z', low_stock: true })], 'c2'),
    });
    renderApp(<InventoryPage />, { permissions: [Permissions.inventoryRead] });
    expect(await screen.findByRole('link', { name: 'Perceuse' })).toBeInTheDocument();
    expect(screen.getByText('Supprimé')).toBeInTheDocument();
    expect(screen.getByText('Stock bas')).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Nouvel objet' })).not.toBeInTheDocument();
    expect(screen.queryByRole('checkbox', { name: /Sélectionner/ })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: /Page suivante/ }));
    expect(await screen.findByRole('cell', { name: '250 g' })).toBeInTheDocument();
    expect(api.find(`GET ${B}/items`).at(-1)?.query.get('cursor')).toBe('c2');
  });

  it('debounces the search and applies filters including the location subtree', async () => {
    const api = mockApi({ ...base, [`GET ${B}/items`]: page([item()]) });
    renderApp(<InventoryPage initial={{ site: 'paris' }} />, { permissions: all });
    await screen.findByRole('link', { name: 'Perceuse' });
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'perc' } });
    await waitFor(() => expect(api.find(`GET ${B}/items`).at(-1)?.query.get('q')).toBe('perc'));
    fireEvent.change(screen.getByLabelText('Type'), { target: { value: 'tool' } });
    fireEvent.change(screen.getByLabelText('Statut'), { target: { value: 'perdu' } });
    fireEvent.change(screen.getByLabelText('Catégorie'), { target: { value: 'Bois' } });
    await userEvent.click(screen.getByLabelText('Stock bas uniquement'));
    await userEvent.click(screen.getByLabelText('Inclure les objets supprimés'));
    await screen.findByRole('option', { name: 'Salle A' });
    fireEvent.change(screen.getByLabelText('Niveau 1'), { target: { value: 'l1' } });
    await waitFor(() => {
      const q = api.find(`GET ${B}/items`).at(-1)?.query;
      expect(Object.fromEntries(q ?? [])).toMatchObject({
        site: 'paris',
        kind: 'tool',
        status: 'perdu',
        category: 'Bois',
        low_stock: 'true',
        include_deleted: 'true',
        location: 'l1',
      });
    });
    fireEvent.change(screen.getByLabelText('Site'), { target: { value: 'lyon' } });
    await waitFor(() =>
      expect(api.find(`GET ${B}/items`).at(-1)?.query.has('location')).toBe(false),
    );
  });

  it('exports items or consumables with the filters and reports errors', async () => {
    stubObjectUrls();
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    let fail = false;
    const api = mockApi({
      ...base,
      [`GET ${B}/items`]: page([]),
      [`GET ${B}/items/export.csv`]: () => (fail ? problem(403, 'forbidden') : new Response('id')),
      [`GET ${B}/consumables/export.csv`]: () => new Response('id'),
    });
    renderApp(<InventoryPage />, { permissions: [Permissions.inventoryRead] });
    expect(
      await screen.findByText('Aucun objet ne correspond à ces critères.'),
    ).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    await waitFor(() => expect(click).toHaveBeenCalled());
    fireEvent.change(screen.getByLabelText('Type'), { target: { value: 'consumable' } });
    await userEvent.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    await waitFor(() => expect(api.find(`GET ${B}/consumables/export.csv`)).toHaveLength(1));
    fireEvent.change(screen.getByLabelText('Type'), { target: { value: 'tool' } });
    fail = true;
    await userEvent.click(screen.getByRole('button', { name: 'Exporter (CSV)' }));
    expect(await screen.findByText(/pas la permission/)).toBeInTheDocument();
  });

  it('validates a CSV with a dry run, shows line errors, then imports', async () => {
    let calls = 0;
    const api = mockApi({
      ...base,
      [`GET ${B}/items`]: page([]),
      [`POST ${B}/locations/import`]: (c: { query: URLSearchParams }) => {
        calls += 1;
        if (calls === 1) {
          return new Response(
            JSON.stringify({
              dry_run: true,
              valid: 0,
              errors: [{ line: 3, column: 'type', message: 'required' }],
            }),
            { status: 422 },
          );
        }
        return c.query.get('dry_run')
          ? { dry_run: true, valid: 2 }
          : {
              dry_run: false,
              valid: 2,
              lines: [
                { line: 2, status: 'created' },
                { line: 3, status: 'exists' },
              ],
            };
      },
    });
    renderApp(<InventoryPage />, { permissions: all });
    await userEvent.click(await screen.findByRole('button', { name: 'Importer (CSV)' }));
    fireEvent.change(screen.getByLabelText('Données à importer'), {
      target: { value: 'locations' },
    });
    expect(screen.getByText('path*')).toBeInTheDocument();
    const file = new File(['site,path,type\n'], 'lieux.csv', { type: 'text/csv' });
    await userEvent.upload(screen.getByLabelText('Fichier CSV'), file);
    fireEvent.submit(screen.getByRole('button', { name: 'Valider le fichier' }));
    expect(await screen.findByText("1 erreur : rien n'a été importé.")).toBeInTheDocument();
    expect(screen.getByText(/Ligne 3, colonne type/)).toBeInTheDocument();
    fireEvent.submit(screen.getByRole('button', { name: 'Valider le fichier' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Importer 2 lignes' }));
    expect(await screen.findByText('1 création, 1 déjà existant(s).')).toBeInTheDocument();
    expect(api.find(`POST ${B}/locations/import`).at(-1)?.query.has('dry_run')).toBe(false);
    await userEvent.click(screen.getByRole('button', { name: 'Fermer' }));
    expect(screen.queryByLabelText('Fichier CSV')).not.toBeInTheDocument();
    expect(IMPORT_COLUMNS.consumables).toContain('unit*');
    expect(IMPORT_COLUMNS.consumables).not.toContain('kind');
  });

  it('runs bulk actions and reports per-item failures', async () => {
    const api = mockApi({
      ...base,
      [`GET ${B}/items`]: page([item(), item({ id: 'i2', name: 'Scie' })]),
      [`POST ${B}/items/bulk`]: {
        results: [
          { id: 'i1', ok: true },
          { id: 'i2', ok: false, error: 'item_deleted' },
        ],
      },
    });
    renderApp(<InventoryPage />, { permissions: all });
    await userEvent.click(
      await screen.findByRole('checkbox', { name: 'Sélectionner tous les objets de la page' }),
    );
    expect(screen.getByText('2 objets sélectionnés')).toBeInTheDocument();
    await userEvent.type(screen.getByLabelText('Nouvelle catégorie'), 'Bois');
    await userEvent.type(screen.getByLabelText(/Nouvelles étiquettes/), 'a, b');
    await userEvent.click(screen.getByRole('button', { name: 'Appliquer' }));
    expect(await screen.findByText('i2 : Cet objet est supprimé.')).toBeInTheDocument();
    expect(api.find(`POST ${B}/items/bulk`)[0]?.body).toEqual({
      ids: ['i1', 'i2'],
      action: 'update',
      patch: { category: 'Bois', tags: ['a', 'b'] },
    });
    fireEvent.change(screen.getByLabelText('Action'), { target: { value: 'status' } });
    fireEvent.change(screen.getAllByLabelText('Statut').at(-1) as HTMLElement, {
      target: { value: 'perdu' },
    });
    await userEvent.type(screen.getByLabelText('Motif (facultatif)'), 'inventaire');
    await userEvent.click(screen.getByRole('button', { name: 'Appliquer' }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/items/bulk`).at(-1)?.body).toMatchObject({
        action: 'status',
        status: 'perdu',
        reason: 'inventaire',
      }),
    );
    fireEvent.change(screen.getByLabelText('Action'), { target: { value: 'move' } });
    fireEvent.change(screen.getAllByLabelText('Site').at(-1) as HTMLElement, {
      target: { value: 'paris' },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Appliquer' }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/items/bulk`).at(-1)?.body).toMatchObject({
        action: 'move',
        site_id: 'paris',
        location_id: '',
      }),
    );
    fireEvent.change(screen.getByLabelText('Action'), { target: { value: 'delete' } });
    expect(screen.getByText(/supprimés après le délai de purge/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Appliquer' }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/items/bulk`).at(-1)?.body).toMatchObject({ action: 'delete' }),
    );
  });
});
