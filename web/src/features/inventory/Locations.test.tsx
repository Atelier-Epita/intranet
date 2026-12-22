import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { sites } from '../../test/fixtures';
import { renderWithRouter } from '../../test/router';
import { location } from '../../test/stockFixtures';
import { chooseOption } from '../../test/ui';
import { LocationsDetails } from './LocationsDetails';

const B = '/v1/inventory';
const types = [
  { id: 'ty1', site_id: 'paris', key: 'room', name: 'Salle', order: 0 },
  { id: 'ty2', site_id: 'paris', key: 'cabinet', name: 'Armoire', order: 10 },
];

function api(extra: Record<string, unknown> = {}) {
  return mockApi({
    'GET /v1/authz/settings/sites': page(sites),
    [`GET ${B}/sites/paris/location-types`]: page(types),
    [`GET ${B}/sites/paris/settings`]: { site_id: 'paris', low_stock_alerts: false },
    [`GET ${B}/locations`]: (c: { query: URLSearchParams }) => {
      if (c.query.get('parent') === 'root') return page([location()]);
      if (c.query.get('parent') === 'l1') {
        return page([location({ id: 'l2', parent_id: 'l1', type: 'cabinet', name: 'Armoire 1' })]);
      }
      return page([]);
    },
    ...extra,
  });
}

const manage = [
  Permissions.inventoryRead,
  Permissions.inventoryUpdate,
  Permissions.locationRead,
  Permissions.locationCreate,
  Permissions.locationUpdate,
  Permissions.locationDelete,
];

function open(permissions: string[]) {
  return renderWithRouter(<LocationsDetails />, {
    url: '/app/inventory?panel=locations',
    permissions,
  });
}

describe('LocationsDetails', () => {
  it('browses the tree read-only without management permissions', async () => {
    const user = userEvent.setup();
    api();
    const { router } = open([Permissions.inventoryRead, Permissions.locationRead]);
    const tree = await screen.findByRole('treegrid', { name: 'Arborescence' });
    expect(within(tree).getByText('Salle A')).toBeInTheDocument();
    expect(await within(tree).findByText('Salle')).toBeInTheDocument();
    await user.click(within(tree).getByRole('button', { name: 'Actions de « Salle A »' }));
    expect((await screen.findAllByRole('menuitem')).map((entry) => entry.textContent)).toEqual([
      'Contenu et étiquette',
    ]);
    await user.keyboard('{Escape}');
    await user.click(within(tree).getByRole('button', { name: /^Déplier Salle A/ }));
    expect(await within(tree).findByText('Armoire 1')).toBeInTheDocument();
    expect(screen.queryByRole('switch')).not.toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: 'Ajouter un emplacement racine' }),
    ).not.toBeInTheDocument();
    await user.click(within(tree).getByText('Armoire 1'));
    await waitFor(() =>
      expect(router.state.location.search).toMatchObject({ location: 'l2', site: 'paris' }),
    );
  });

  it('creates, edits, moves and deletes nodes and toggles low-stock alerts', async () => {
    const user = userEvent.setup();
    const calls = api({
      [`POST ${B}/locations`]: location({ id: 'l3' }),
      [`PATCH ${B}/locations/l1`]: location(),
      [`POST ${B}/locations/l2/move`]: location(),
      [`DELETE ${B}/locations/l1`]: problem(409, 'location_not_empty'),
      [`PUT ${B}/sites/paris/settings`]: { site_id: 'paris', low_stock_alerts: true },
    });
    open(manage);
    const tree = await screen.findByRole('treegrid', { name: 'Arborescence' });

    await user.click(await screen.findByRole('switch', { name: /Alertes de stock bas/ }));
    await waitFor(() =>
      expect(calls.find(`PUT ${B}/sites/paris/settings`)[0]?.body).toEqual({
        low_stock_alerts: true,
      }),
    );

    await user.click(screen.getByRole('button', { name: 'Ajouter un emplacement racine' }));
    let dialog = await screen.findByRole('dialog', { name: 'Ajouter un emplacement racine' });
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'A/B');
    await user.click(within(dialog).getByRole('button', { name: "Ajouter l'emplacement" }));
    expect(
      await within(dialog).findByText('Le nom ne peut pas contenir « / ».'),
    ).toBeInTheDocument();
    await user.clear(within(dialog).getByRole('textbox', { name: /^Nom/ }));
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Atelier');
    await user.click(within(dialog).getByRole('button', { name: "Ajouter l'emplacement" }));
    await waitFor(() =>
      expect(calls.find(`POST ${B}/locations`)[0]?.body).toEqual({
        site_id: 'paris',
        type: 'room',
        name: 'Atelier',
      }),
    );

    await user.click(within(tree).getByRole('button', { name: 'Actions de « Salle A »' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Ajouter dedans' }));
    dialog = await screen.findByRole('dialog', { name: 'Ajouter dans « Salle A »' });
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Étagère');
    await chooseOption(user, 'Type de nœud', 'Armoire', dialog);
    await user.click(within(dialog).getByRole('button', { name: "Ajouter l'emplacement" }));
    await waitFor(() =>
      expect(calls.find(`POST ${B}/locations`)[1]?.body).toMatchObject({
        parent_id: 'l1',
        type: 'cabinet',
      }),
    );

    await user.click(within(tree).getByRole('button', { name: 'Actions de « Salle A »' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Modifier' }));
    dialog = await screen.findByRole('dialog', { name: "Modifier l'emplacement" });
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), ' bis');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(calls.find(`PATCH ${B}/locations/l1`)[0]?.body).toMatchObject({ name: 'Salle A bis' }),
    );

    await user.click(within(tree).getByRole('button', { name: /^Déplier Salle A/ }));
    await within(tree).findByText('Armoire 1');
    await user.click(within(tree).getByRole('button', { name: 'Actions de « Armoire 1 »' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Déplacer' }));
    dialog = await screen.findByRole('dialog', { name: 'Déplacer « Armoire 1 »' });
    await user.click(within(dialog).getByRole('button', { name: 'Déplacer avec son contenu' }));
    await waitFor(() =>
      expect(calls.find(`POST ${B}/locations/l2/move`)[0]?.body).toEqual({ parent_id: '' }),
    );

    await user.click(within(tree).getByRole('button', { name: 'Actions de « Salle A »' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: /Supprimer « Salle A »/ });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(calls.find(`DELETE ${B}/locations/l1`)).toHaveLength(1));
  });

  it('opens the contents and the label of a node', async () => {
    const user = userEvent.setup();
    api();
    const { router } = open([Permissions.inventoryRead, Permissions.locationRead]);
    const tree = await screen.findByRole('treegrid', { name: 'Arborescence' });
    await user.click(within(tree).getByRole('button', { name: 'Actions de « Salle A »' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Contenu et étiquette' }));
    await waitFor(() =>
      expect(router.state.location.search).toMatchObject({ panel: 'location', id: 'l1' }),
    );
  });

  it('manages node types', async () => {
    const user = userEvent.setup();
    const calls = api({
      [`PATCH ${B}/location-types/ty1`]: types[0],
      [`DELETE ${B}/location-types/ty2`]: noContent(),
      [`POST ${B}/sites/paris/location-types`]: { ...types[0], id: 'ty3' },
    });
    open(manage);
    const section = (await screen.findByRole('heading', { name: 'Types de nœuds' })).closest(
      'section',
    ) as HTMLElement;
    const room = await within(section).findByRole('form', { name: 'room' });
    await user.type(within(room).getByRole('textbox', { name: 'Nom' }), 's');
    await user.click(within(room).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(calls.find(`PATCH ${B}/location-types/ty1`)[0]?.body).toEqual({
        key: 'room',
        name: 'Salles',
        order: 0,
      }),
    );
    await user.click(within(section).getByRole('button', { name: 'Supprimer Armoire' }));
    const confirm = await screen.findByRole('dialog', { name: /Supprimer le type/ });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(calls.find(`DELETE ${B}/location-types/ty2`)).toHaveLength(1));

    const add = within(section).getByRole('form', { name: 'Ajouter le type' });
    await user.type(within(add).getByRole('textbox', { name: /Clé/ }), 'Bad Key');
    expect(within(add).getByRole('textbox', { name: /Clé/ })).toHaveAttribute(
      'aria-invalid',
      'true',
    );
    await user.clear(within(add).getByRole('textbox', { name: /Clé/ }));
    await user.type(within(add).getByRole('textbox', { name: /Clé/ }), 'shelf');
    await user.type(within(add).getByRole('textbox', { name: /^Nom/ }), 'Étagère');
    await user.click(within(add).getByRole('button', { name: 'Ajouter le type' }));
    await waitFor(() =>
      expect(calls.find(`POST ${B}/sites/paris/location-types`)[0]?.body).toEqual({
        key: 'shelf',
        name: 'Étagère',
        order: 20,
      }),
    );
  });
});
