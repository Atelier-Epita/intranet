import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { setAdminMode } from '../../api/adminMode';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { imageFile, removeCamera } from '../../test/camera';
import { sites } from '../../test/fixtures';
import { routerMock } from '../../test/routerMock';
import { item, location, stubObjectUrls } from '../../test/stockFixtures';
import { ItemDetailPage, type ItemTab } from './ItemDetailPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  setAdminMode(false);
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const B = '/v1/inventory';
const full = item({
  location_id: 'l2',
  category: 'Électroportatif',
  brand: 'Bosch',
  tags: ['bois'],
  photos: ['f1'],
  required_training_type_ids: ['t1', 't2'],
  custody: { sheet_id: 's1', since: '2026-10-01T10:00:00Z' },
  purchase: { price: 120, supplier: 'Leroy', date: '2025-01-02' },
  custom_fields: { tension: '18V' },
});

function base(extra: Record<string, unknown> = {}) {
  return {
    'GET /v1/authz/settings/sites': page(sites),
    [`GET ${B}/items/i1`]: full,
    [`GET ${B}/locations/l2`]: {
      ...location({ id: 'l2', name: 'Armoire 1' }),
      ancestors: [location()],
    },
    [`GET ${B}/locations`]: page([location()]),
    [`GET ${B}/items/i1/label.svg`]: () =>
      new Response('<svg/>', { headers: { 'Content-Type': 'image/svg+xml' } }),
    'GET /v1/members/training-types': page([
      { id: 't1', name: 'Perceuse', validity_days: 0 },
      { id: 't2', name: 'Atelier bois', validity_days: 0 },
    ]),
    'GET /v1/members/kc-1/trainings': page([{ id: 'v1', training_id: 't1', active: true }]),
    'GET /v1/files/f1/url': { url: 'https://s3/f1', variant: 'thumb', expires_at: '' },
    ...extra,
  };
}

function render(tab: ItemTab, permissions: string[], onTab = vi.fn()) {
  return renderApp(<ItemDetailPage itemId="i1" tab={tab} onTab={onTab} />, { permissions });
}

describe('ItemDetailPage overview', () => {
  it('shows properties, location, custody, indicative trainings, photos and label', async () => {
    const { create } = stubObjectUrls();
    mockApi(base());
    render('apercu', [Permissions.inventoryRead]);
    expect(await screen.findByRole('heading', { name: 'Perceuse' })).toBeInTheDocument();
    expect(screen.getByText('Bosch')).toBeInTheDocument();
    expect(screen.getByText('Leroy · 120 € · 2 janv. 2025')).toBeInTheDocument();
    expect(screen.getByText('18V')).toBeInTheDocument();
    const crumbs = await screen.findByRole('navigation', { name: "Chemin de l'emplacement" });
    expect(within(crumbs).getByRole('link', { name: 'Salle A' })).toBeInTheDocument();
    expect(within(crumbs).getByRole('link', { name: 'Armoire 1' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: "Voir la fiche d'emprunt" })).toBeInTheDocument();
    expect(await screen.findByText('Non validée')).toBeInTheDocument();
    expect(screen.getByText(/Indicatif/)).toBeInTheDocument();
    expect(await screen.findByRole('img', { name: 'Photo de Perceuse n° 1' })).toBeInTheDocument();
    expect(await screen.findByRole('img', { name: /Étiquette A-7K3QZ0MD/ })).toHaveAttribute(
      'src',
      'blob:mock',
    );
    expect(create).toHaveBeenCalled();
    expect(screen.queryByRole('link', { name: 'Modifier' })).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Actions' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: "Imprimer l'étiquette" })).not.toBeInTheDocument();
  });

  it('updates photos, status, location and prints labels', async () => {
    stubObjectUrls();
    removeCamera();
    const api = mockApi(
      base({
        'POST /v1/files': { id: 'f2' },
        [`PATCH ${B}/items/i1`]: (c: { body: { photos: string[] } }) => ({
          ...full,
          version: 4,
          photos: c.body.photos,
        }),
        [`PUT ${B}/items/i1/status`]: { ...full, status: 'en_maintenance' },
        [`POST ${B}/items/i1/move`]: full,
        [`POST ${B}/items/i1/print-label`]: { item_id: 'i1', short_code: 'A', copies: 2 },
      }),
    );
    render('apercu', [
      Permissions.inventoryRead,
      Permissions.inventoryUpdate,
      Permissions.labelPrint,
    ]);
    await userEvent.upload(await screen.findByLabelText('Ajouter une photo'), imageFile());
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/items/i1`)[0]?.body).toEqual({
        photos: ['f1', 'f2'],
        version: 3,
      }),
    );
    await userEvent.click(screen.getByRole('button', { name: 'Retirer Photo de Perceuse n° 1' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/items/i1`)[1]?.body).toEqual({ photos: ['f2'], version: 4 }),
    );
    const owner = (api.find('POST /v1/files')[0]?.body as FormData | undefined)?.get('owner');
    expect(owner).toBe('atl:inventory:paris:item/i1');

    const statusForm = screen.getByRole('form', { name: 'Changer le statut' });
    fireEvent.change(within(statusForm).getByLabelText('Statut'), {
      target: { value: 'en_maintenance' },
    });
    await userEvent.type(within(statusForm).getByLabelText('Motif (facultatif)'), 'courroie');
    await userEvent.click(within(statusForm).getByRole('button', { name: 'Changer le statut' }));
    await waitFor(() =>
      expect(api.find(`PUT ${B}/items/i1/status`)[0]?.body).toEqual({
        status: 'en_maintenance',
        reason: 'courroie',
      }),
    );

    const moveForm = screen.getByRole('form', { name: "Déplacer l'objet" });
    fireEvent.change(within(moveForm).getByLabelText('Site de destination'), {
      target: { value: 'lyon' },
    });
    await userEvent.click(within(moveForm).getByRole('button', { name: 'Déplacer' }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/items/i1/move`)[0]?.body).toEqual({
        site_id: 'lyon',
        location_id: '',
      }),
    );

    fireEvent.change(screen.getByLabelText("Nombre d'exemplaires"), { target: { value: '2' } });
    await userEvent.click(screen.getByRole('button', { name: "Imprimer l'étiquette" }));
    expect(await screen.findByText('Impression de 2 étiquettes demandée.')).toBeInTheDocument();
  });

  it('deletes, restores and force deletes in admin mode', async () => {
    stubObjectUrls();
    setAdminMode(true);
    let deleted = false;
    const api = mockApi(
      base({
        [`GET ${B}/items/i1`]: () =>
          deleted ? { ...full, deleted_at: '2026-10-07T00:00:00Z' } : full,
        [`DELETE ${B}/items/i1`]: (c: { query: URLSearchParams }) => {
          if (c.query.get('force')) return noContent();
          deleted = true;
          return { ...full, deleted_at: '2026-10-07T00:00:00Z', purge_at: '2026-10-08T00:00:00Z' };
        },
        [`POST ${B}/items/i1/restore`]: problem(409, 'item_not_deleted'),
      }),
    );
    render('apercu', [Permissions.inventoryRead, Permissions.inventoryDelete]);
    await userEvent.click(await screen.findByRole('button', { name: 'Supprimer' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer.*Supprimer$/ }));
    expect(await screen.findByText(/suppression définitive le/)).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: "Restaurer l'objet" }));
    expect(await screen.findByText("Cet objet n'est pas supprimé.")).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Supprimer définitivement' }));
    await userEvent.type(screen.getByLabelText(/Pour confirmer/), 'A-7K3QZ0MD');
    await userEvent.click(screen.getByRole('button', { name: /Confirmer.*définitivement/ }));
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({ to: '/app/inventaire' }),
    );
    expect(api.find(`DELETE ${B}/items/i1`).at(-1)?.query.get('force')).toBe('true');
  });
});

describe('ItemDetailPage tabs', () => {
  it('switches tabs and hides the stock tab of non consumables', async () => {
    stubObjectUrls();
    mockApi(base());
    const onTab = vi.fn();
    render('stock', [Permissions.inventoryRead], onTab);
    const tabs = await screen.findByRole('tablist');
    expect(within(tabs).queryByRole('tab', { name: 'Stock' })).not.toBeInTheDocument();
    expect(within(tabs).getByRole('tab', { name: 'Aperçu' })).toHaveAttribute(
      'aria-selected',
      'true',
    );
    await userEvent.click(within(tabs).getByRole('tab', { name: 'Historique' }));
    expect(onTab).toHaveBeenCalledWith('historique');
  });

  it('lists stock movements and records one', async () => {
    const consumable = item({
      kind: 'consumable',
      unit: 'm',
      quantity: 12.5,
      low_stock: true,
      project_id: 'p1',
    });
    const api = mockApi({
      [`GET ${B}/items/i1`]: consumable,
      [`GET ${B}/items/i1/movements`]: page([
        {
          id: 'e1',
          at: '2026-10-01T10:00:00Z',
          item_id: 'i1',
          type: 'in',
          quantity: 10,
          delta: 10,
          balance: 12.5,
          reason: 'achat',
          reference: 'BR-1',
        },
      ]),
      [`POST ${B}/items/i1/movements`]: (c: { body: unknown }) =>
        (c.body as { quantity: number }).quantity > 100
          ? problem(409, 'insufficient_stock')
          : { item: { ...consumable, quantity: 10 }, movement: {} },
    });
    render('stock', [Permissions.inventoryRead, Permissions.stockAdjust]);
    expect(await screen.findByText('achat · BR-1')).toBeInTheDocument();
    expect(screen.getAllByText('12,5 m').length).toBeGreaterThan(0);
    await userEvent.type(screen.getByLabelText('Quantité'), '2,5');
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer le mouvement' }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/items/i1/movements`)[0]?.body).toEqual({
        type: 'out',
        quantity: 2.5,
        project_id: 'p1',
        version: 3,
      }),
    );
    fireEvent.change(screen.getByLabelText('Type'), { target: { value: 'adjust' } });
    expect(screen.getByText(/Correction signée/)).toBeInTheDocument();
    await userEvent.type(screen.getByLabelText('Quantité'), '200');
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer le mouvement' }));
    expect(await screen.findByText('Stock insuffisant pour cette sortie.')).toBeInTheDocument();
  });

  it('shows the timeline', async () => {
    mockApi({
      [`GET ${B}/items/i1`]: full,
      [`GET ${B}/items/i1/history`]: page([
        {
          id: 'h1',
          kind: 'move',
          type: 'inventory.item.moved',
          at: '2026-10-01T10:00:00Z',
          data: { to: 'l2', list: ['a', 'b'], nested: {} },
        },
      ]),
    });
    render('historique', [Permissions.inventoryRead]);
    expect(await screen.findByText('Déplacement')).toBeInTheDocument();
    expect(screen.getByText(/to : l2 · list : a, b/)).toBeInTheDocument();
  });
});
