import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ArrangeInput } from '../../api/salesTypes';
import { Permissions } from '../../lib/permissions';
import { type ApiCall, mockApi, noContent, page, problem } from '../../test/app';
import { currentSearch, renderWithRouter } from '../../test/router';
import { category, effective, product, SELLER } from '../../test/salesFixtures';
import { chooseOption } from '../../test/ui';
import { CatalogueHome } from './CatalogueHome';

const B = '/v1/sales';
const CATEGORIES = [
  category({ id: 'C1', name: 'Bois' }),
  category({ id: 'C2', name: 'Panneaux', parent_id: 'C1' }),
  category({ id: 'C3', name: 'Marquage', version: 4 }),
];
const PRODUCTS = [
  product({ id: 'P1', name: 'Étagère', sku: 'ETG', category_id: 'C1', version: 2 }),
  product({ id: 'P2', name: 'Table', sku: 'TAB', category_id: 'C1', active: false }),
  product({ id: 'P3', name: 'Gravure', sku: 'GRV', category_id: 'C3', position: 3 }),
  product({ id: 'P4', name: 'Divers', sku: '', category_id: '' }),
];

/** Lists like the server: by category (`none` without one), or by text. */
function listing({ query }: ApiCall) {
  const wanted = query.get('category_id');
  const q = query.get('q')?.toLowerCase();
  return page(
    PRODUCTS.filter((p) =>
      wanted ? (p.category_id || 'none') === wanted : !q || p.name.toLowerCase().includes(q),
    ),
  );
}
const ROUTES = {
  [`GET ${B}/categories`]: page(CATEGORIES),
  [`GET ${B}/products`]: listing,
};
const names = () => screen.getAllByRole('row').map((r) => r.getAttribute('aria-label'));
const row = (name: string) => screen.getByRole('row', { name });

async function open(options: { permissions?: string[]; url?: string } = {}) {
  const result = renderWithRouter(<CatalogueHome />, {
    url: '/app/sales',
    permissions: SELLER,
    ...options,
  });
  await screen.findByRole('treegrid', { name: 'Arborescence du catalogue' });
  return result;
}
const user = () => userEvent.setup();
type User = ReturnType<typeof user>;
const expand = (u: User, name: string) =>
  u.click(within(row(name)).getByRole('button', { name: /^Déplier/ }));
async function menu(u: User, name: string, action: string) {
  await u.click(within(row(name)).getByRole('button', { name: /^Actions/ }));
  await u.click(await screen.findByRole('menuitem', { name: action }));
}
async function moveTo(u: User, name: string, destination: string) {
  await menu(u, name, 'Déplacer vers…');
  const dialog = await screen.findByRole('dialog', { name: `Déplacer « ${name} »` });
  await chooseOption(u, 'Destination', destination, dialog);
  await u.click(within(dialog).getByRole('button', { name: 'Déplacer' }));
  await screen.findByRole('region', { name: 'Déplacements à enregistrer' });
}

describe('catalogue tree', () => {
  it('loads the articles of a category when it opens', async () => {
    const u = user();
    const api = mockApi(ROUTES);
    await open({ permissions: [Permissions.salesProductRead] });
    expect(names()).toEqual(['Bois', 'Marquage', 'Sans catégorie']);
    expect(api.find(`GET ${B}/products`)).toHaveLength(0);
    await expand(u, 'Bois');
    await screen.findByText('Étagère');
    expect(names()).toEqual(['Bois', 'Panneaux', 'Étagère', 'Table', 'Marquage', 'Sans catégorie']);
    expect(within(row('Étagère')).getByText('12,50 €')).toBeInTheDocument();
    expect(within(row('Étagère')).getByText('ETG')).toBeInTheDocument();
    await expand(u, 'Sans catégorie');
    expect(await screen.findByText('Divers')).toBeInTheDocument();
    await expand(u, 'Panneaux');
    expect(await screen.findByText('Aucun produit dans cette catégorie.')).toBeInTheDocument();
    // Read only: nothing to create nor to move.
    expect(screen.queryByRole('button', { name: /Déplacer|Nouve/ })).not.toBeInTheDocument();
    expect(within(row('Bois')).queryByRole('button', { name: /Actions/ })).not.toBeInTheDocument();
  });

  it('loads the next pages and retries a failure', async () => {
    const u = user();
    let fail = true;
    mockApi({
      ...ROUTES,
      [`GET ${B}/products`]: ({ query }: ApiCall) => {
        if (fail) return problem(503, 'service_unavailable');
        return query.get('cursor') ? page([PRODUCTS[1]]) : page([PRODUCTS[0]], 'next');
      },
    });
    await open();
    await expand(u, 'Bois');
    const retry = await screen.findByRole('button', { name: 'Réessayer' });
    fail = false;
    await u.click(retry);
    await screen.findByText('Étagère');
    await u.click(screen.getByRole('button', { name: 'Afficher la suite' }));
    expect(await screen.findByText('Table')).toBeInTheDocument();
    expect(screen.getByText('Étagère')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Afficher la suite' })).not.toBeInTheDocument();
  });

  it('saves the moves at once, after the articles already there', async () => {
    const u = user();
    const api = mockApi({
      ...ROUTES,
      [`POST ${B}/catalogue/arrange`]: { categories: [], products: [] },
    });
    await open();
    await expand(u, 'Bois');
    await screen.findByText('Étagère');
    await moveTo(u, 'Étagère', 'Marquage');
    await moveTo(u, 'Marquage', 'Bois');
    expect(screen.getAllByText('2 déplacements à enregistrer')).not.toHaveLength(0);
    await u.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${B}/catalogue/arrange`)).toHaveLength(1));
    expect(api.find(`POST ${B}/catalogue/arrange`)[0]?.body).toEqual({
      categories: [{ id: 'C3', version: 4, parent_id: 'C1', position: 1 }],
      products: [{ id: 'P1', version: 2, category_id: 'C3', position: 4 }],
    });
    await waitFor(() =>
      expect(screen.queryByRole('region', { name: /Déplacements/ })).not.toBeInTheDocument(),
    );
  });

  it.each([
    ['concurrent_modification', 409, {}, /modifiées entre-temps/],
    ['category_cycle', 409, {}, /l'une de ses sous-catégories/],
    ['validation_failed', 422, { fields: { 'categories[0].parent_id': 'depth' } }, /6 niveaux/],
    [
      'validation_failed',
      422,
      { fields: { 'categories[0].parent_id': 'self_required' } },
      /groupe d'options obligatoire/,
    ],
  ])('keeps the moves after %s', async (code, status, extra, message) => {
    const u = user();
    const api = mockApi({
      ...ROUTES,
      [`POST ${B}/catalogue/arrange`]: () => problem(status, code, extra),
    });
    await open();
    await moveTo(u, 'Marquage', 'Bois');
    const before = api.find(`GET ${B}/categories`).length;
    await u.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByText(message)).toBeInTheDocument();
    expect(within(row('Marquage')).getByText('Déplacé')).toBeInTheDocument();
    expect(api.find(`GET ${B}/categories`).length > before).toBe(status === 409);
    await u.click(screen.getByRole('button', { name: 'Annuler' }));
    expect(screen.queryByText('Déplacé')).not.toBeInTheDocument();
  });

  it('filters, and moves an article found by the search', async () => {
    const u = user();
    const api = mockApi({
      ...ROUTES,
      [`GET ${B}/products/P3`]: { ...PRODUCTS[2], version: 9 },
      [`POST ${B}/catalogue/arrange`]: { categories: [], products: [] },
    });
    await open();
    await u.type(screen.getByRole('searchbox', { name: 'Rechercher dans le catalogue' }), 'grav');
    await screen.findByText('Gravure');
    await waitFor(() => expect(names()).toEqual(['Marquage', 'Gravure']));
    await moveTo(u, 'Gravure', 'Sans catégorie');
    expect(names()).toEqual(['Sans catégorie', 'Gravure']);
    await u.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${B}/catalogue/arrange`)).toHaveLength(1));
    expect(api.find(`POST ${B}/catalogue/arrange`)[0]?.body).toEqual({
      categories: [],
      products: [{ id: 'P3', version: 9, category_id: '', position: 1 }],
    });
  });

  it('places an article first among more than 500 in several requests, explained on failure', async () => {
    const u = user();
    const many = Array.from({ length: 510 }, (_, i) =>
      product({ id: `A${String(i).padStart(3, '0')}`, name: `Pièce ${i}`, category_id: 'C1' }),
    );
    const pageOf = (query: URLSearchParams) => {
      const from = Number(query.get('cursor') ?? 0);
      const to = from + Number(query.get('limit'));
      return { items: many.slice(from, to), ...(to < many.length && { next_cursor: String(to) }) };
    };
    let calls = 0;
    const api = mockApi({
      ...ROUTES,
      [`GET ${B}/products`]: ({ query }: ApiCall) =>
        query.get('category_id') === 'C1' ? pageOf(query) : page(PRODUCTS.slice(2, 3)),
      [`GET ${B}/products/P3`]: PRODUCTS[2],
      [`POST ${B}/catalogue/arrange`]: () =>
        ++calls === 2 ? problem(503, 'unavailable') : { categories: [], products: [] },
    });
    await open();
    await expand(u, 'Marquage');
    await screen.findByText('Gravure');
    await expand(u, 'Bois');
    // Only the first page is shown: the save reads the others.
    await screen.findByText('Pièce 0');
    await menu(u, 'Gravure', 'Déplacer vers…');
    const dialog = await screen.findByRole('dialog', { name: 'Déplacer « Gravure »' });
    await chooseOption(u, 'Destination', 'Bois', dialog);
    await chooseOption(u, 'Position', 'En premier', dialog);
    await u.click(within(dialog).getByRole('button', { name: 'Déplacer' }));
    await u.click(await screen.findByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByText(/aucun n'est encore fait/)).toBeInTheDocument();
    const sent = api.find(`POST ${B}/catalogue/arrange`).map((c) => c.body as ArrangeInput);
    expect(sent.map((s) => s.products.length)).toEqual([500, 11]);
    expect(sent[0]?.products.some((p) => p.id === 'P3')).toBe(false);
    expect(sent[1]?.products).toContainEqual(expect.objectContaining({ id: 'P3', position: 0 }));
    await u.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(screen.queryByText('Déplacé')).not.toBeInTheDocument());
  });

  it('says that an article found by the search is already in the category', async () => {
    const u = user();
    mockApi(ROUTES);
    await open();
    await u.type(screen.getByRole('searchbox', { name: 'Rechercher dans le catalogue' }), 'grav');
    await waitFor(() => expect(names()).toEqual(['Marquage', 'Gravure']));
    await menu(u, 'Gravure', 'Déplacer vers…');
    const dialog = await screen.findByRole('dialog', { name: 'Déplacer « Gravure »' });
    await u.click(within(dialog).getByRole('button', { name: 'Déplacer' }));
    expect(await within(dialog).findByText(/s'y trouve déjà/)).toBeInTheDocument();
    await chooseOption(u, 'Destination', 'Bois', dialog);
    expect(within(dialog).queryByText(/s'y trouve déjà/)).toBeNull();
  });

  it('matches category names in the search', async () => {
    const u = user();
    mockApi(ROUTES);
    await open();
    const search = screen.getByRole('searchbox', { name: 'Rechercher dans le catalogue' });
    await u.type(search, 'panneaux');
    await waitFor(() => expect(names()).toEqual(['Bois', 'Panneaux']));
    await u.clear(search);
    await u.type(search, 'zzz');
    expect(await screen.findByText('Aucun résultat dans le catalogue.')).toBeInTheDocument();
  });

  it('creates an article prefilled with the settings of its category', async () => {
    const u = user();
    const api = mockApi({
      ...ROUTES,
      [`GET ${B}/categories/C3/effective`]: effective({
        attributes: [],
        fields: [{ key: 'texte', label: 'Texte à graver', type: 'text', required: true }],
        defaults: {
          kind: 'service',
          unit: 'pièce',
          vat_rate_bp: 1000,
          tasks: [{ name: 'Graver', mode: 'per_unit' }],
        },
      }),
      [`POST ${B}/products`]: product(),
    });
    const { router } = await open();
    await menu(u, 'Marquage', 'Ajouter un produit');
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau produit' });
    await waitFor(() =>
      expect(within(dialog).getByRole('button', { name: 'pièce Unité' })).toBeInTheDocument(),
    );
    await u.click(within(dialog).getByText('Personnalisation'));
    expect(await within(dialog).findByText('Texte à graver')).toBeInTheDocument();
    await u.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Plaque');
    await u.type(within(dialog).getByRole('textbox', { name: /Prix de vente/ }), '5');
    await u.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${B}/products`)).toHaveLength(1));
    expect(api.find(`POST ${B}/products`)[0]?.body).toMatchObject({
      category_id: 'C3',
      kind: 'service',
      unit: 'pièce',
      vat_rate_bp: 1000,
      tasks: [{ name: 'Graver', mode: 'per_unit' }],
      fields: [],
      option_groups: [],
    });
    await waitFor(() => expect(currentSearch(router)).not.toMatch(/modal|parent/));
  });

  it('adds a subcategory and deletes an article', async () => {
    const u = user();
    const api = mockApi({
      ...ROUTES,
      [`GET ${B}/categories/C3/effective`]: effective(),
      [`POST ${B}/categories`]: category(),
      [`DELETE ${B}/products/P3`]: noContent(),
    });
    await open();
    await menu(u, 'Marquage', 'Ajouter une sous-catégorie');
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle catégorie' });
    await u.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Laser');
    await u.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${B}/categories`)).toHaveLength(1));
    expect(api.find(`POST ${B}/categories`)[0]?.body).toMatchObject({
      name: 'Laser',
      parent_id: 'C3',
    });
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await expand(u, 'Marquage');
    await screen.findByText('Gravure');
    await menu(u, 'Gravure', 'Supprimer');
    const confirm = await screen.findByRole('dialog', { name: /Supprimer « Gravure »/ });
    await u.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find(`DELETE ${B}/products/P3`)).toHaveLength(1));
  });

  it('switches to the table', async () => {
    const u = user();
    mockApi(ROUTES);
    const { router } = await open();
    await u.click(screen.getByRole('button', { name: 'Tableau' }));
    expect(await screen.findByRole('rowheader', { name: /Étagère/ })).toBeInTheDocument();
    expect(currentSearch(router)).toBe('?view=table');
    await u.click(screen.getByRole('button', { name: 'Arborescence' }));
    expect(await screen.findByRole('treegrid')).toBeInTheDocument();
  });
});
