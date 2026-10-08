import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { sites } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { item, location } from '../../test/stockFixtures';
import { chooseOption } from '../../test/ui';
import { ItemCreateModal, ItemEditRouteModal } from './ItemFormModal';
import {
  decimal,
  EMPTY_ITEM,
  parseCustomFields,
  toPatch,
  validateItem,
  valuesOf,
} from './itemForm';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const B = '/v1/inventory';
const base = {
  'GET /v1/authz/settings/sites': page(sites),
  'GET /v1/members/training-types': page([{ id: 't1', name: 'Bois', validity_days: 0 }]),
  [`GET ${B}/locations`]: (c: { query: URLSearchParams }) =>
    c.query.get('parent') === 'root' ? page([location()]) : page([]),
};
const perms = [Permissions.inventoryRead, Permissions.inventoryCreate, Permissions.inventoryUpdate];

describe('itemForm', () => {
  it('parses, validates and converts values', () => {
    expect(decimal(' 12,5 ')).toBe(12.5);
    expect(decimal('')).toBeUndefined();
    expect(parseCustomFields('a=1\nbad\n b = 2 ')).toEqual({ a: '1', b: '2' });
    expect(validateItem(EMPTY_ITEM, true)).toEqual({ name: 'required', site_id: 'required' });
    expect(
      validateItem(
        {
          ...EMPTY_ITEM,
          name: 'x'.repeat(201),
          site_id: 'p',
          price: '-1',
          tags: 'y'.repeat(41),
          custom_fields: 'nokey',
        },
        true,
      ),
    ).toEqual({ name: 'max', price: 'invalid', tags: 'max', custom_fields: 'invalid' });
    const consumable = valuesOf(item({ kind: 'consumable', unit: 'g', low_stock_threshold: 5 }));
    expect(toPatch({ ...consumable, low_stock_threshold: '' }, 3)).toMatchObject({
      clear_low_stock_threshold: true,
      required_training_type_ids: undefined,
      version: 3,
    });
  });
});

describe('ItemCreateModal', () => {
  it('validates, creates a consumable and opens it in the slide-out', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`POST ${B}/items`]: item({ id: 'i9', name: 'Fil PLA', kind: 'consumable' }),
    });
    const { router } = renderWithRouter(<ItemCreateModal />, {
      url: '/app/inventory?modal=item-new',
      permissions: perms,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvel objet' });
    await user.click(within(dialog).getByRole('button', { name: 'Nouvel objet' }));
    expect(await within(dialog).findAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    await chooseOption(user, 'Type', 'Consommable', dialog);
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Fil PLA');
    await chooseOption(user, 'Site', 'Paris', dialog);
    await chooseOption(user, 'Niveau 1', 'Salle A', dialog);
    await chooseOption(user, 'Unité', 'g', dialog);
    await user.type(within(dialog).getByRole('textbox', { name: 'Quantité initiale' }), '1000');
    await user.type(within(dialog).getByRole('textbox', { name: 'Étiquettes' }), 'pla, 3d');
    await user.click(within(dialog).getByRole('button', { name: 'Nouvel objet' }));
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=item&id=i9'));
    expect(api.find(`POST ${B}/items`)[0]?.body).toMatchObject({
      kind: 'consumable',
      name: 'Fil PLA',
      site_id: 'paris',
      location_id: 'l1',
      unit: 'g',
      quantity: 1000,
      tags: ['pla', '3d'],
    });
  });

  it('shows server field errors next to the fields', async () => {
    const user = userEvent.setup();
    mockApi({
      ...base,
      [`POST ${B}/items`]: problem(422, 'validation_failed', { fields: { name: 'exists' } }),
    });
    renderWithRouter(<ItemCreateModal />, { url: '/?modal=item-new', permissions: perms });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvel objet' });
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Scie');
    await chooseOption(user, 'Site', 'Lyon', dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Nouvel objet' }));
    expect(
      await within(dialog).findByText('Corrigez les champs signalés puis réessayez.'),
    ).toBeInTheDocument();
    expect(within(dialog).getByRole('textbox', { name: /^Nom/ })).toHaveAttribute(
      'aria-invalid',
      'true',
    );
  });
});

describe('ItemEditRouteModal', () => {
  it('loads the item and saves a patch with its version', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${B}/items/i1`]: item({ brand: 'Bosch', required_training_type_ids: ['t1'] }),
      [`PATCH ${B}/items/i1`]: item({ brand: 'Makita' }),
    });
    const { router } = renderWithRouter(<ItemEditRouteModal />, {
      url: '/app/inventory?modal=item-edit&id=i1',
      permissions: perms,
    });
    const brand = await screen.findByRole('textbox', { name: 'Marque' });
    const dialog = screen.getByRole('dialog', { name: "Modifier l'objet" });
    expect(brand).toHaveValue('Bosch');
    expect(await within(dialog).findByRole('checkbox', { name: 'Bois' })).toBeChecked();
    await user.clear(brand);
    await user.type(brand, 'Makita');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(currentSearch(router)).toBe(''));
    expect(api.find(`PATCH ${B}/items/i1`)[0]?.body).toMatchObject({
      brand: 'Makita',
      required_training_type_ids: ['t1'],
      version: 3,
    });
  });

  it('reports a missing item', async () => {
    mockApi({ ...base, [`GET ${B}/items/i1`]: problem(404, 'item_not_found') });
    renderWithRouter(<ItemEditRouteModal />, {
      url: '/?modal=item-edit&id=i1',
      permissions: perms,
    });
    const dialog = await screen.findByRole('dialog', { name: "Modifier l'objet" });
    expect(await within(dialog).findByRole('alert')).toBeInTheDocument();
  });
});
