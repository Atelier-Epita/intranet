import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { setBorrowingContext } from '../../lib/borrowingContext';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { sites } from '../../test/fixtures';
import { routerMock } from '../../test/routerMock';
import { item, location, stubObjectUrls } from '../../test/stockFixtures';
import { LocationsPage } from './LocationsPage';
import { QrResolvePage } from './QrResolvePage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  routerMock.navigate.mockClear();
  sessionStorage.clear();
});

const B = '/v1/inventory';
const types = page([
  { id: 'ty1', site_id: 'paris', key: 'room', name: 'Salle', order: 0 },
  { id: 'ty2', site_id: 'paris', key: 'furniture', name: 'Meuble', order: 10 },
]);
const all = [
  Permissions.locationRead,
  Permissions.locationCreate,
  Permissions.locationUpdate,
  Permissions.locationDelete,
  Permissions.inventoryUpdate,
];

function routes(extra: Record<string, unknown> = {}) {
  return {
    'GET /v1/authz/settings/sites': page(sites),
    [`GET ${B}/sites/paris/location-types`]: types,
    [`GET ${B}/sites/paris/settings`]: { site_id: 'paris', low_stock_alerts: false },
    [`GET ${B}/locations`]: (c: { query: URLSearchParams }) =>
      c.query.get('parent') === 'root'
        ? page([location(), location({ id: 'l3', name: 'Salle B' })])
        : c.query.get('parent') === 'l1'
          ? page([location({ id: 'l2', parent_id: 'l1', type: 'furniture', name: 'Armoire 1' })])
          : page([]),
    ...extra,
  };
}

describe('LocationsPage', () => {
  it('browses the tree read-only without management permissions', async () => {
    mockApi(routes());
    renderApp(<LocationsPage />, { permissions: [Permissions.locationRead] });
    expect(await screen.findByText('Salle A')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Déplier Salle A' }));
    expect(await screen.findByText('Armoire 1')).toBeInTheDocument();
    expect(screen.getAllByText('Meuble').length).toBeGreaterThan(0);
    await userEvent.click(screen.getByRole('button', { name: 'Déplier Armoire 1' }));
    expect(await screen.findByText('Aucun sous-emplacement.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Ajouter dedans' })).not.toBeInTheDocument();
    expect(screen.queryByText('Types de nœuds')).not.toBeInTheDocument();
    expect(screen.queryByLabelText(/Alertes de stock bas/)).not.toBeInTheDocument();
  });

  it('creates, edits, moves and deletes nodes and toggles low-stock alerts', async () => {
    const api = mockApi(
      routes({
        [`POST ${B}/locations`]: location({ id: 'l9' }),
        [`PATCH ${B}/locations/l1`]: location(),
        [`POST ${B}/locations/l3/move`]: location(),
        [`DELETE ${B}/locations/l3`]: problem(409, 'location_not_empty'),
        [`PUT ${B}/sites/paris/settings`]: { site_id: 'paris', low_stock_alerts: true },
      }),
    );
    renderApp(<LocationsPage />, { permissions: all });
    const toggle = await screen.findByLabelText('Alertes de stock bas sur ce site');
    await waitFor(() => expect(toggle).toBeEnabled());
    await userEvent.click(toggle);
    await waitFor(() => expect(toggle).toBeChecked());
    expect(api.find(`PUT ${B}/sites/paris/settings`)[0]?.body).toEqual({ low_stock_alerts: true });

    await userEvent.click(screen.getByText('Ajouter un emplacement racine'));
    const rootForm = screen
      .getByRole('button', { name: "Ajouter l'emplacement" })
      .closest('form') as HTMLElement;
    await userEvent.type(within(rootForm).getByLabelText('Nom'), 'Salle/C');
    expect(within(rootForm).getByText('Le nom ne peut pas contenir « / ».')).toBeInTheDocument();
    await userEvent.clear(within(rootForm).getByLabelText('Nom'));
    await userEvent.type(within(rootForm).getByLabelText('Nom'), 'Salle C');
    await screen.findAllByRole('option', { name: 'Meuble' });
    await userEvent.click(within(rootForm).getByRole('button', { name: "Ajouter l'emplacement" }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/locations`)[0]?.body).toEqual({
        site_id: 'paris',
        type: 'room',
        name: 'Salle C',
      }),
    );

    const [editA] = screen.getAllByRole('button', { name: 'Modifier' });
    await userEvent.click(editA as HTMLElement);
    const editForm = screen.getByDisplayValue('Salle A').closest('form') as HTMLElement;
    fireEvent.change(within(editForm).getByLabelText('Type de nœud'), {
      target: { value: 'furniture' },
    });
    await userEvent.click(within(editForm).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/locations/l1`)[0]?.body).toMatchObject({
        name: 'Salle A',
        type: 'furniture',
      }),
    );

    const moveB = screen.getAllByRole('button', { name: 'Déplacer' })[1] as HTMLElement;
    await userEvent.click(moveB);
    const parent = await screen.findByRole('group', { name: 'Nouveau parent (vide = racine)' });
    await within(parent).findByRole('option', { name: 'Salle A' });
    expect(within(parent).queryByRole('option', { name: 'Salle B' })).not.toBeInTheDocument();
    fireEvent.change(within(parent).getByLabelText('Niveau 1'), { target: { value: 'l1' } });
    await userEvent.click(screen.getByRole('button', { name: 'Déplacer avec son contenu' }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/locations/l3/move`)[0]?.body).toEqual({ parent_id: 'l1' }),
    );

    const del = screen.getAllByRole('button', { name: 'Supprimer' });
    await userEvent.click(del[1] as HTMLElement);
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    expect(await screen.findByText(/contient encore des sous-emplacements/)).toBeInTheDocument();
  });

  it('manages node types', async () => {
    const api = mockApi(
      routes({
        [`PATCH ${B}/location-types/ty2`]: types.items[1],
        [`DELETE ${B}/location-types/ty2`]: noContent(),
        [`POST ${B}/sites/paris/location-types`]: problem(409, 'location_type_exists'),
      }),
    );
    renderApp(<LocationsPage />, {
      permissions: [Permissions.locationRead, Permissions.locationUpdate],
    });
    const section = (await screen.findByRole('heading', { name: 'Types de nœuds' })).closest(
      'section',
    ) as HTMLElement;
    const furniture = await within(section).findByDisplayValue('Meuble');
    await userEvent.clear(furniture);
    await userEvent.type(furniture, 'Armoire');
    await userEvent.click(
      within(section).getAllByRole('button', { name: 'Enregistrer' })[1] as HTMLElement,
    );
    await waitFor(() =>
      expect(api.find(`PATCH ${B}/location-types/ty2`)[0]?.body).toEqual({
        key: 'furniture',
        name: 'Armoire',
        order: 10,
      }),
    );
    await userEvent.click(
      within(section).getAllByRole('button', { name: 'Supprimer' })[1] as HTMLElement,
    );
    await userEvent.click(within(section).getByRole('button', { name: /Confirmer/ }));
    await waitFor(() => expect(api.find(`DELETE ${B}/location-types/ty2`)).toHaveLength(1));
    const add = within(section).getByRole('form', { name: 'Ajouter le type' });
    await userEvent.type(within(add).getByLabelText('Clé'), 'Bac');
    expect(within(add).getByLabelText('Clé')).toHaveAttribute('aria-invalid', 'true');
    await userEvent.clear(within(add).getByLabelText('Clé'));
    await userEvent.type(within(add).getByLabelText('Clé'), 'bin');
    await userEvent.type(within(add).getByLabelText('Nom'), 'Bac');
    await userEvent.click(within(add).getByRole('button', { name: 'Ajouter le type' }));
    expect(await screen.findByText('Ce type existe déjà.')).toBeInTheDocument();
    expect(api.find(`POST ${B}/sites/paris/location-types`)[0]?.body).toEqual({
      key: 'bin',
      name: 'Bac',
      order: 20,
    });
  });
});

describe('QrResolvePage', () => {
  it('opens the item page', async () => {
    mockApi({ [`GET ${B}/resolve/A-1`]: item() });
    renderApp(<QrResolvePage code="A-1" />);
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({
        to: '/app/inventory/$itemId',
        params: { itemId: 'i1' },
        replace: true,
      }),
    );
  });

  it('returns to the ongoing borrowing action of the tab', async () => {
    stubObjectUrls();
    setBorrowingContext('/app/borrowing/s1');
    mockApi({ [`GET ${B}/resolve/A-1`]: item() });
    renderApp(<QrResolvePage code="A-1" />);
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({
        href: '/app/borrowing/s1?add=i1',
        replace: true,
      }),
    );
  });

  it('reports unknown codes', async () => {
    mockApi({});
    renderApp(<QrResolvePage code="ZZ" />);
    expect(await screen.findByText(/Élément introuvable/)).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Étiquette ZZ' })).toBeInTheDocument();
  });
});
