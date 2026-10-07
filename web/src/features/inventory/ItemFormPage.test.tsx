import { fireEvent, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { sites } from '../../test/fixtures';
import { routerMock } from '../../test/routerMock';
import { item, location } from '../../test/stockFixtures';
import { ItemCreatePage, ItemEditPage } from './ItemFormPage';
import {
  decimal,
  EMPTY_ITEM,
  parseCustomFields,
  toPatch,
  validateItem,
  valuesOf,
} from './itemForm';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  routerMock.navigate.mockClear();
});

const B = '/v1/inventory';
const base = {
  'GET /v1/authz/settings/sites': page(sites),
  'GET /v1/members/training-types': page([{ id: 't1', name: 'Bois', validity_days: 0 }]),
  [`GET ${B}/locations`]: (c: { query: URLSearchParams }) =>
    c.query.get('parent') === 'root' ? page([location()]) : page([]),
};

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

describe('ItemCreatePage', () => {
  it('validates, creates a consumable and opens it', async () => {
    const api = mockApi({ ...base, [`POST ${B}/items`]: item({ id: 'i9' }) });
    renderApp(<ItemCreatePage />);
    await userEvent.click(screen.getByRole('button', { name: 'Nouvel objet' }));
    expect(screen.getAllByText('Ce champ est obligatoire.')).toHaveLength(2);
    fireEvent.change(screen.getByLabelText(/^Type/), { target: { value: 'consumable' } });
    await userEvent.type(screen.getByLabelText(/^Nom/), 'Fil PLA');
    await screen.findByRole('option', { name: 'Paris' });
    fireEvent.change(screen.getByLabelText(/^Site/), { target: { value: 'paris' } });
    await screen.findByRole('option', { name: 'Salle A' });
    fireEvent.change(screen.getByLabelText('Niveau 1'), { target: { value: 'l1' } });
    fireEvent.change(screen.getByLabelText(/^Unité/), { target: { value: 'g' } });
    await userEvent.type(screen.getByLabelText('Quantité initiale'), '1000');
    await userEvent.type(screen.getByLabelText('Coût unitaire (€)'), '0,03');
    await userEvent.type(screen.getByLabelText('Étiquettes'), 'pla, noir');
    await userEvent.type(screen.getByLabelText('Champs personnalisés'), 'couleur=noir');
    expect(screen.queryByText('Formations recommandées (indicatif)')).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Nouvel objet' }));
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({
        to: '/app/inventaire/$itemId',
        params: { itemId: 'i9' },
      }),
    );
    expect(api.find(`POST ${B}/items`)[0]?.body).toEqual({
      kind: 'consumable',
      name: 'Fil PLA',
      site_id: 'paris',
      location_id: 'l1',
      unit: 'g',
      quantity: 1000,
      unit_cost: 0.03,
      tags: ['pla', 'noir'],
      custom_fields: { couleur: 'noir' },
    });
  });

  it('shows server field errors', async () => {
    mockApi({
      ...base,
      [`POST ${B}/items`]: problem(422, 'validation_failed', { fields: { name: 'max' } }),
    });
    renderApp(<ItemCreatePage />);
    await userEvent.type(screen.getByLabelText(/^Nom/), 'Scie');
    await screen.findByRole('option', { name: 'Paris' });
    fireEvent.change(screen.getByLabelText(/^Site/), { target: { value: 'paris' } });
    await userEvent.click(screen.getByLabelText('Bois'));
    await userEvent.click(screen.getByRole('button', { name: 'Nouvel objet' }));
    expect(await screen.findByText('Valeur trop longue.')).toBeInTheDocument();
  });
});

describe('ItemEditPage', () => {
  it('edits an item with optimistic concurrency', async () => {
    const api = mockApi({
      ...base,
      [`GET ${B}/items/i1`]: item({
        brand: 'Bosch',
        purchase: { price: 10 },
        required_training_type_ids: ['t1'],
      }),
      [`PATCH ${B}/items/i1`]: item(),
    });
    renderApp(<ItemEditPage itemId="i1" />);
    const brand = await screen.findByLabelText('Marque');
    expect(brand).toHaveValue('Bosch');
    expect(screen.queryByLabelText(/^Site/)).not.toBeInTheDocument();
    await userEvent.clear(brand);
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PATCH ${B}/items/i1`)).toHaveLength(1));
    expect(api.find(`PATCH ${B}/items/i1`)[0]?.body).toMatchObject({
      name: 'Perceuse',
      brand: '',
      purchase: { price: 10 },
      required_training_type_ids: ['t1'],
      version: 3,
    });
  });
});
