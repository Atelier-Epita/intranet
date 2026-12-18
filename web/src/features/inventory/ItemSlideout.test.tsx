import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { setAdminMode } from '../../api/adminMode';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { imageFile, removeCamera } from '../../test/camera';
import { sites } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { item, location, stubObjectUrls } from '../../test/stockFixtures';
import { chooseOption } from '../../test/ui';
import { ItemSlideout } from './ItemSlideout';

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
    [`GET ${B}/label-templates`]: page([{ id: 'medium', width_mm: 62, height_mm: 29, logo: true }]),
    [`GET ${B}/items/i1`]: full,
    [`GET ${B}/locations/l2`]: {
      ...location({ id: 'l2', name: 'Armoire 1' }),
      ancestors: [location()],
    },
    [`GET ${B}/locations`]: (c: { query: URLSearchParams }) =>
      c.query.get('parent') === 'root' ? page([location()]) : page([]),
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

function open(permissions: string[], tab?: string) {
  const url = `/app/inventory?panel=item&id=i1${tab ? `&tab=${tab}` : ''}`;
  return renderWithRouter(<ItemSlideout />, { url, permissions });
}

const update = [Permissions.inventoryRead, Permissions.inventoryUpdate];

describe('ItemSlideout', () => {
  it('offers to borrow an available item (label QR scanned without a borrowing in progress)', async () => {
    mockApi(base({ [`GET ${B}/items/i1`]: item({ status: 'available' }) }));
    open([Permissions.inventoryRead, Permissions.borrowingCreate]);
    const panel = await screen.findByRole('dialog', { name: 'Perceuse' });
    expect(await within(panel).findByRole('link', { name: 'Emprunter cet objet' })).toHaveAttribute(
      'href',
      '/app/borrowing?modal=sheet-new&add=i1',
    );
  });

  it('does not offer to borrow without the permission or a held item', async () => {
    mockApi(base());
    open([Permissions.inventoryRead, Permissions.borrowingCreate]);
    const panel = await screen.findByRole('dialog', { name: 'Perceuse' });
    expect(await within(panel).findByText('Bosch')).toBeInTheDocument();
    expect(
      within(panel).queryByRole('link', { name: 'Emprunter cet objet' }),
    ).not.toBeInTheDocument();
  });

  it('shows properties, location, custody, indicative trainings and photos read-only', async () => {
    mockApi(base());
    open([Permissions.inventoryRead]);
    const panel = await screen.findByRole('dialog', { name: 'Perceuse' });
    expect(await within(panel).findByText('Bosch')).toBeInTheDocument();
    expect(within(panel).getByText('A-7K3QZ0MD')).toBeInTheDocument();
    expect(within(panel).getByText('Leroy · 120 € · 2 janv. 2025')).toBeInTheDocument();
    expect(within(panel).getByText('18V')).toBeInTheDocument();
    const crumbs = await within(panel).findByRole('navigation', {
      name: "Chemin de l'emplacement",
    });
    expect(within(crumbs).getByRole('link', { name: 'Armoire 1' })).toHaveAttribute(
      'href',
      expect.stringContaining('location=l2'),
    );
    expect(within(panel).getByRole('link', { name: "Voir la fiche d'emprunt" })).toHaveAttribute(
      'href',
      '/app/borrowing?panel=sheet&id=s1',
    );
    expect(await within(panel).findByText('Non validée')).toBeInTheDocument();
    expect(within(panel).getByText(/Indicatif/)).toBeInTheDocument();
    expect(
      await within(panel).findByRole('img', { name: 'Photo de Perceuse n° 1' }),
    ).toBeInTheDocument();
    expect(within(panel).queryByRole('button', { name: 'Modifier' })).not.toBeInTheDocument();
    expect(within(panel).queryByRole('button', { name: /Retirer/ })).not.toBeInTheDocument();
  });

  it('updates photos, status and location, and edits the item', async () => {
    const user = userEvent.setup();
    removeCamera();
    const api = mockApi(
      base({
        'POST /v1/files': { id: 'f2' },
        [`PATCH ${B}/items/i1`]: (c: { body: { photos?: string[]; name?: string } }) => ({
          ...full,
          version: 4,
          photos: c.body.photos ?? full.photos,
          name: c.body.name ?? full.name,
        }),
        [`PUT ${B}/items/i1/status`]: { ...full, status: 'in_maintenance' },
        [`POST ${B}/items/i1/move`]: full,
      }),
    );
    open(update);
    const panel = await screen.findByRole('dialog', { name: 'Perceuse' });
    await user.upload(await within(panel).findByLabelText('Ajouter une photo'), imageFile());
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/items/i1`)[0]?.body).toEqual({
        photos: ['f1', 'f2'],
        version: 3,
      }),
    );
    expect((api.find('POST /v1/files')[0]?.body as FormData | undefined)?.get('owner')).toBe(
      'atl:inventory:paris:item/i1',
    );
    await user.click(within(panel).getByRole('button', { name: 'Retirer Photo de Perceuse n° 1' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/items/i1`)[1]?.body).toEqual({ photos: ['f2'], version: 4 }),
    );

    await user.click(within(panel).getByRole('button', { name: 'Changer le statut' }));
    let dialog = await screen.findByRole('dialog', { name: 'Changer le statut' });
    await chooseOption(user, 'Statut', 'En maintenance', dialog);
    await user.type(within(dialog).getByRole('textbox', { name: /Motif/ }), 'Révision');
    await user.click(within(dialog).getByRole('button', { name: 'Changer le statut' }));
    await waitFor(() =>
      expect(api.find(`PUT ${B}/items/i1/status`)[0]?.body).toEqual({
        status: 'in_maintenance',
        reason: 'Révision',
      }),
    );

    await user.click(within(panel).getByRole('button', { name: 'Déplacer' }));
    dialog = await screen.findByRole('dialog', { name: "Déplacer l'objet" });
    await chooseOption(user, 'Site de destination', 'Lyon', dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Déplacer' }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/items/i1/move`)[0]?.body).toEqual({
        site_id: 'lyon',
        location_id: '',
      }),
    );

    await user.click(within(panel).getByRole('button', { name: 'Modifier' }));
    dialog = await screen.findByRole('dialog', { name: "Modifier l'objet" });
    const name = within(dialog).getByRole('textbox', { name: /Nom/ });
    await user.clear(name);
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(await within(dialog).findByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(name, 'Perceuse 18V');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/items/i1`).at(-1)?.body).toMatchObject({
        name: 'Perceuse 18V',
        version: 3,
      }),
    );
    await waitFor(() =>
      expect(screen.queryByRole('dialog', { name: "Modifier l'objet" })).not.toBeInTheDocument(),
    );
  });

  it('deletes, restores and force deletes in admin mode', async () => {
    const user = userEvent.setup();
    setAdminMode(true);
    let deleted = false;
    const api = mockApi(
      base({
        [`GET ${B}/items/i1`]: () =>
          deleted ? { ...full, deleted_at: '2026-10-01T00:00:00Z' } : full,
        [`DELETE ${B}/items/i1`]: (c: { query: URLSearchParams }) => {
          if (c.query.get('force')) return new Response(null, { status: 204 });
          deleted = true;
          return { ...full, deleted_at: '2026-10-01T00:00:00Z', purge_at: '2026-11-01T00:00:00Z' };
        },
        [`POST ${B}/items/i1/restore`]: () => {
          deleted = false;
          return full;
        },
      }),
    );
    const { router } = open([Permissions.inventoryRead, Permissions.inventoryDelete]);
    const panel = await screen.findByRole('dialog', { name: 'Perceuse' });
    await user.click(await within(panel).findByRole('button', { name: "Plus d'actions" }));
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    let confirm = await screen.findByRole('dialog', { name: 'Supprimer « Perceuse » ?' });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    expect(await within(panel).findByText(/suppression définitive le/)).toBeInTheDocument();

    await user.click(within(panel).getByRole('button', { name: "Plus d'actions" }));
    await user.click(await screen.findByRole('menuitem', { name: "Restaurer l'objet" }));
    await waitFor(() => expect(api.find(`POST ${B}/items/i1/restore`)).toHaveLength(1));

    await user.click(within(panel).getByRole('button', { name: "Plus d'actions" }));
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer définitivement' }));
    confirm = await screen.findByRole('dialog', { name: 'Supprimer définitivement' });
    const go = within(confirm).getByRole('button', { name: 'Supprimer définitivement' });
    expect(go).toBeDisabled();
    await user.type(within(confirm).getByRole('textbox'), 'A-7K3QZ0MD');
    await user.click(go);
    await waitFor(() => expect(currentSearch(router)).toBe(''));
    expect(api.find(`DELETE ${B}/items/i1`).at(-1)?.query.get('force')).toBe('true');
  });

  it('switches tabs through the URL and hides the stock tab of non consumables', async () => {
    const user = userEvent.setup();
    stubObjectUrls();
    mockApi(
      base({
        [`GET ${B}/items/i1/history`]: page([
          {
            id: 'h1',
            kind: 'move',
            type: 'item.moved',
            at: '2026-10-02T10:00:00Z',
            data: { to: 'l2', x: { y: 1 } },
          },
        ]),
        [`POST ${B}/items/i1/print-label`]: problem(503, 'service_unavailable'),
      }),
    );
    const { router } = open([Permissions.inventoryRead, Permissions.labelPrint]);
    const panel = await screen.findByRole('dialog', { name: 'Perceuse' });
    const tabs = await within(panel).findByRole('tablist', { name: "Sections de l'objet" });
    expect(within(tabs).queryByRole('tab', { name: 'Stock' })).not.toBeInTheDocument();
    await user.click(within(tabs).getByRole('tab', { name: 'Historique' }));
    expect(await within(panel).findByText('Déplacement')).toBeInTheDocument();
    expect(within(panel).getByText('to : l2')).toBeInTheDocument();
    expect(currentSearch(router)).toBe('?panel=item&id=i1&tab=history');
    await user.click(within(tabs).getByRole('tab', { name: 'Étiquette' }));
    expect(await within(panel).findByRole('img', { name: /Étiquette A-7K3QZ0MD/ })).toHaveAttribute(
      'src',
      'blob:mock',
    );
    await user.click(within(panel).getByRole('button', { name: "Imprimer l'étiquette" }));
    expect(await within(panel).findByRole('alert')).toBeInTheDocument();
  });

  it('lists stock movements and records one', async () => {
    const user = userEvent.setup();
    const consumable = item({ kind: 'consumable', unit: 'g', quantity: 500, low_stock: true });
    const api = mockApi(
      base({
        [`GET ${B}/items/i1`]: consumable,
        [`GET ${B}/items/i1/movements`]: page([
          {
            id: 'm1',
            at: '2026-10-01T10:00:00Z',
            item_id: 'i1',
            type: 'in',
            quantity: 500,
            delta: 500,
            balance: 500,
            reason: 'Achat',
          },
        ]),
        [`POST ${B}/items/i1/movements`]: {
          item: { ...consumable, quantity: 450 },
          movement: { id: 'm2' },
        },
      }),
    );
    open([Permissions.inventoryRead, Permissions.stockAdjust], 'stock');
    const panel = await screen.findByRole('dialog', { name: 'Perceuse' });
    expect(await within(panel).findByText('500 g')).toBeInTheDocument();
    expect(await within(panel).findByRole('rowheader', { name: '+500' })).toBeInTheDocument();
    await user.click(within(panel).getByRole('button', { name: 'Nouveau mouvement' }));
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau mouvement' });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer le mouvement' }));
    expect(await within(dialog).findByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(within(dialog).getByRole('textbox', { name: /Quantité/ }), '-3');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer le mouvement' }));
    expect(await within(dialog).findByText('Valeur invalide.')).toBeInTheDocument();
    await user.clear(within(dialog).getByRole('textbox', { name: /Quantité/ }));
    await user.type(within(dialog).getByRole('textbox', { name: /Quantité/ }), '50');
    await user.type(within(dialog).getByRole('textbox', { name: /Référence/ }), 'BR-1');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer le mouvement' }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/items/i1/movements`)[0]?.body).toEqual({
        type: 'out',
        quantity: 50,
        reference: 'BR-1',
        version: 3,
      }),
    );
    expect(await within(panel).findByText('450 g')).toBeInTheDocument();
  });

  it('shows reserved and available stock with the open reservations', async () => {
    const consumable = item({
      kind: 'consumable',
      unit: 'g',
      quantity: 500,
      reserved: 200,
      reservations: [
        {
          key: 'sales:order/O1/line/L1',
          quantity: 200,
          reason: 'Commande C-PARIS-2026-0001',
          created_at: '2026-12-09T10:00:00Z',
          updated_at: '2026-12-09T10:00:00Z',
        },
      ],
    });
    mockApi(
      base({
        [`GET ${B}/items/i1`]: consumable,
        [`GET ${B}/items/i1/movements`]: page([]),
      }),
    );
    open([Permissions.inventoryRead], 'stock');
    const panel = await screen.findByRole('dialog', { name: 'Perceuse' });
    expect(await within(panel).findByText('300 g')).toBeInTheDocument();
    expect(within(panel).getByText(/200 g — Commande C-PARIS-2026-0001/)).toBeInTheDocument();
  });
});
