import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { item, location, stubObjectUrls } from '../../test/stockFixtures';
import { LocationDetails } from './LocationDetails';

const B = '/v1/inventory';
const cabinet = location({
  id: 'l2',
  parent_id: 'l1',
  type: 'cabinet',
  name: 'Armoire 1',
  description: 'Clé au bureau',
  short_code: 'L-7K3QZ0MD',
});
const shelf = location({ id: 'l3', parent_id: 'l2', name: 'Étagère haute' });

function open(extra: Record<string, unknown> = {}, tab = '') {
  const calls = mockApi({
    [`GET ${B}/locations/l2`]: {
      ...cabinet,
      ancestors: [{ id: 'l1', name: 'Salle A', type: 'room' }],
    },
    [`GET ${B}/locations`]: page([shelf]),
    [`GET ${B}/sites/paris/location-types`]: page([
      { id: 'ty2', site_id: 'paris', key: 'cabinet', name: 'Armoire', order: 10 },
    ]),
    [`GET ${B}/items`]: page([
      item({ location_id: 'l2', status: 'borrowed' }),
      item({
        id: 'i2',
        kind: 'consumable',
        name: 'Vis',
        unit: 'piece',
        quantity: 40,
        low_stock: true,
        location_id: 'l3',
        short_code: 'A-00000002',
      }),
    ]),
    ...extra,
  });
  const view = renderWithRouter(<LocationDetails />, {
    url: `/app/inventory?panel=location&id=l2${tab}`,
    permissions: [Permissions.inventoryRead, Permissions.locationRead, Permissions.labelPrint],
  });
  return { calls, ...view };
}

describe('LocationDetails', () => {
  it('lists the items stored in the location, the ones out included', async () => {
    const { calls, router } = open();
    const dialog = await screen.findByRole('dialog', { name: 'Armoire 1' });
    const stored = await within(dialog).findByRole('list', { name: 'À ranger ici' });
    const [drill, screws] = within(stored).getAllByRole('link');
    expect(drill).toHaveTextContent('Perceuse');
    expect(drill).toHaveTextContent('Emprunté');
    await waitFor(() => expect(screws).toHaveTextContent(/40.*Étagère haute.*Stock bas/));
    expect(calls.find(`GET ${B}/items`)[0]?.query.get('location')).toBe('l2');
    expect(within(dialog).getByText('L-7K3QZ0MD')).toBeInTheDocument();
    expect(within(dialog).getByText('Clé au bureau')).toBeInTheDocument();
    expect(within(dialog).getByRole('link', { name: 'Salle A' })).toHaveAttribute(
      'href',
      expect.stringContaining('id=l1'),
    );
    expect(within(dialog).getByRole('link', { name: 'Étagère haute' })).toHaveAttribute(
      'href',
      expect.stringContaining('id=l3'),
    );
    await userEvent.click(drill as HTMLElement);
    await waitFor(() =>
      expect(router.state.location.search).toMatchObject({ panel: 'item', id: 'i1' }),
    );
  });

  it('says when nothing belongs there', async () => {
    open({ [`GET ${B}/items`]: page([]), [`GET ${B}/locations`]: page([]) });
    expect(await screen.findByText("Aucun objet n'est rangé ici.")).toBeInTheDocument();
    expect(screen.queryByText("Emplacements à l'intérieur")).not.toBeInTheDocument();
  });

  it('prints the label of the location', async () => {
    stubObjectUrls();
    const { calls } = open(
      {
        [`GET ${B}/label-templates`]: page([
          { id: 'medium', width_mm: 62, height_mm: 29, logo: true },
        ]),
        [`GET ${B}/locations/l2/label.svg`]: () =>
          new Response('<svg/>', { headers: { 'Content-Type': 'image/svg+xml' } }),
        [`POST ${B}/locations/l2/print-label`]: { copies: 1 },
      },
      '&tab=label',
    );
    expect(
      await screen.findByRole('img', { name: 'Étiquette L-7K3QZ0MD de Armoire 1 avec QR code' }),
    ).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: "Imprimer l'étiquette" }));
    await waitFor(() =>
      expect(calls.find(`POST ${B}/locations/l2/print-label`)[0]?.body).toEqual({
        copies: 1,
        template: 'medium',
      }),
    );
  });

  it('reports a location that no longer exists', async () => {
    open({ [`GET ${B}/locations/l2`]: problem(404, 'location_not_found') });
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });
});
