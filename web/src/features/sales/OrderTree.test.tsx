import { screen, waitFor, within } from '@testing-library/react';
import userEvent, { type UserEvent } from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { OrderInput } from '../../api/salesTypes';
import { type ApiCall, mockApi, page, problem } from '../../test/app';
import { financeBase } from '../../test/financeFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import {
  asset,
  CONFIGURATION,
  effective,
  OPTION_CATEGORIES,
  optionProduct,
  order,
  orderLine,
  product,
  promotion,
  SELLER,
  variant,
} from '../../test/salesFixtures';
import { chooseOption, pickAsync } from '../../test/ui';
import { OrdersPage } from './OrdersPage';

const B = '/v1/sales';
const plain = product({ variants: [], variant_axes: [] });
const base = {
  ...financeBase,
  [`GET ${B}/orders`]: page([]),
  [`GET ${B}/products`]: ({ query }: ApiCall) =>
    page(query.get('category_id') ? [optionProduct()] : [plain]),
  [`GET ${B}/products/P1`]: plain,
  [`GET ${B}/products/P2`]: optionProduct(),
  [`GET ${B}/products/P1/configuration`]: CONFIGURATION,
  [`GET ${B}/products/P2/configuration`]: {
    fields: [{ key: 'text', label: 'Texte à marquer', type: 'text', required: true }],
    option_groups: [],
  },
  [`GET ${B}/categories`]: page(OPTION_CATEGORIES),
  [`GET ${B}/categories/C1/effective`]: effective({ attributes: [] }),
  [`GET ${B}/categories/C3/effective`]: effective({ attributes: [] }),
  [`GET ${B}/promotions`]: page([promotion({ scope: 'line' })]),
};
const stored = (id: string) => ({ id, name: `${id}.png`, content_type: 'image/webp' });

/** Saved order: one article with its option. */
const saved = order({
  lines: [
    orderLine({ id: 'L1', description: 'Pull', category_id: 'C1', quantity: 10 }),
    orderLine({
      id: 'L2',
      kind: 'option',
      parent_line_id: 'L1',
      per_parent: 1,
      quantity: 10,
      product_id: 'P2',
      category_id: 'C3',
      description: 'Marquage dos',
      personalization: [{ key: 'text', label: 'Texte à marquer', type: 'text', text: 'Judo' }],
    }),
    orderLine({ id: 'L3', description: 'Veste', category_id: 'C1' }),
  ],
});

async function open(doc = 'new', name: string | RegExp = 'Nouvelle commande') {
  const { router } = renderWithRouter(<OrdersPage />, {
    url: `/app/sales/orders?modal=order-edit&doc=${doc}`,
    permissions: SELLER,
  });
  return { dialog: await screen.findByRole('dialog', { name }), router };
}

const save = (user: UserEvent, dialog: HTMLElement, name = 'Enregistrer') =>
  user.click(within(dialog).getByRole('button', { name }));
const line = (dialog: HTMLElement, n: string) =>
  within(dialog).getByRole('group', { name: `Ligne ${n}` });
const bodyOf = (call: ApiCall | undefined) => call?.body as OrderInput;

describe('variant of a line', () => {
  it('offers the couples that exist, with their price and pictures', async () => {
    const user = userEvent.setup();
    const of = (colour: string, size: string, price_cents: number) =>
      variant({ sku: `SW-${colour}-${size}`, values: { colour, size }, price_cents });
    const sweat = product({
      variant_axes: ['colour', 'size'],
      variants: [of('Blanc', 'L', 1761), of('Blanc', 'XXXL', 1812), of('Marine', 'L', 1761)],
    });
    const colours = { key: 'colour', label: 'Couleur', type: 'enum', required: false } as const;
    const api = mockApi({
      ...base,
      [`GET ${B}/products`]: page([sweat]),
      [`GET ${B}/products/P1`]: sweat,
      [`GET ${B}/products/P1/configuration`]: { fields: [], option_groups: [] },
      [`GET ${B}/products/P1/assets`]: page([
        asset({ id: 'A1', role: 'reference', name: 'Blanc', values: { colour: 'Blanc' } }),
        asset({ id: 'A2', role: 'reference', name: 'Marine', values: { colour: 'Marine' } }),
      ]),
      [`GET ${B}/categories/C1/effective`]: effective({
        attributes: [colours, { ...colours, key: 'size', label: 'Taille' }],
      }),
      [`POST ${B}/orders`]: order(),
    });
    const { dialog } = await open();
    await chooseOption(user, 'Site', 'Paris');
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter une ligne' }));
    await pickAsync(user, 'Produit du catalogue', 'tsh', /T-shirt/, dialog);
    await chooseOption(user, /Taille/, /^XXXL/, dialog);
    const price = within(dialog).getByRole('textbox', { name: /^Prix/ });
    expect(price).toHaveValue('18,12');
    const pictures = await within(dialog).findByRole('list', { name: 'Références visuelles' });
    expect(within(pictures).getAllByRole('listitem')).toHaveLength(1);

    // Navy does not exist in XXXL: the line moves to a size that does.
    await user.click(within(dialog).getByRole('button', { name: /Couleur/ }));
    const navy = await screen.findByRole('option', { name: /Marine/ });
    expect(navy).toHaveTextContent("N'existe pas en XXXL");
    await user.click(navy);
    await waitFor(() => expect(price).toHaveValue('17,61'));
    await save(user, dialog);
    await waitFor(() => expect(api.find(`POST ${B}/orders`)).toHaveLength(1));
    const [sold] = bodyOf(api.find(`POST ${B}/orders`)[0]).lines;
    expect(sold).toMatchObject({ product_id: 'P1', variant_sku: 'SW-Marine-L' });
    expect(sold).not.toHaveProperty('unit_price_cents');
  });
});

describe('order lines with options', () => {
  it('adds an option of an accepted group, with its own quantity and text', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...base, [`POST ${B}/orders`]: order() });
    const { dialog } = await open();
    await chooseOption(user, 'Site', 'Paris');
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter une ligne' }));
    // A single line has no tree: as quick as before.
    expect(within(dialog).queryByRole('treegrid')).toBeNull();
    await pickAsync(user, 'Produit du catalogue', 'tsh', /T-shirt/, dialog);
    const quantity = within(dialog).getByRole('textbox', { name: /^Quantité/ });
    await user.clear(quantity);
    await user.type(quantity, '10');
    const group = await within(dialog).findByRole('region', { name: /^Finitions/ });
    expect(within(group).getByText('Obligatoire')).toBeInTheDocument();
    expect(within(group).getByText('0 / 2')).toBeInTheDocument();
    await pickAsync(user, 'Ajouter une option', 'marq', /Marquage texte/, dialog);
    const search = api.find(`GET ${B}/products`).at(-1)?.query;
    expect(search?.get('category_id')).toBe('C2');
    expect(search?.get('descendants')).toBe('true');

    const option = await within(dialog).findByRole('group', { name: 'Ligne 1.1' });
    const units = within(option).getByRole('textbox', { name: /Quantité par unité/ });
    await user.clear(units);
    await user.type(units, '2');
    expect(within(option).getByText('20 au total')).toBeInTheDocument();
    await user.type(
      await within(option).findByRole('textbox', { name: /Texte à marquer/ }),
      'Bravo',
    );
    expect(within(option).queryByRole('textbox', { name: /Remise/ })).toBeNull();
    expect(within(dialog).getByText('Total HT des lignes : 185,00 €')).toBeInTheDocument();
    const tree = within(dialog).getByRole('treegrid');
    expect(within(tree).getAllByRole('row')).toHaveLength(2);
    await save(user, dialog);
    await waitFor(() => expect(api.find(`POST ${B}/orders`)).toHaveLength(1));
    expect(bodyOf(api.find(`POST ${B}/orders`)[0]).lines).toMatchObject([
      {
        product_id: 'P1',
        quantity: 10,
        options: [
          { product_id: 'P2', quantity: 2, personalization: [{ key: 'text', text: 'Bravo' }] },
        ],
      },
    ]);
  });

  it('moves an option to another line accepting it, with the keyboard menu', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${B}/orders/O1`]: saved,
      [`PUT ${B}/orders/O1`]: saved,
    });
    const { dialog } = await open('O1', saved.number);
    await within(dialog).findByRole('region', { name: /^Finitions/ });
    await user.click(within(dialog).getByRole('button', { name: 'Actions de Marquage dos' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Déplacer vers…' }));
    const move = await screen.findByRole('dialog', { name: /Déplacer/ });
    await chooseOption(user, 'Destination', 'Veste', move);
    await user.click(within(move).getByRole('button', { name: 'Déplacer' }));
    await save(user, dialog);
    await waitFor(() => expect(api.find(`PUT ${B}/orders/O1`)).toHaveLength(1));
    const { lines } = bodyOf(api.find(`PUT ${B}/orders/O1`)[0]);
    expect(lines.map((l) => [l.id, l.options?.map((o) => o.id)])).toEqual([
      ['L1', undefined],
      ['L3', ['L2']],
    ]);
  });

  it('shows the errors of the server on the right option, which opens', async () => {
    const user = userEvent.setup();
    mockApi({
      ...base,
      [`GET ${B}/orders/O1`]: { ...saved, lines: [saved.lines[2], ...saved.lines.slice(0, 2)] },
      [`PUT ${B}/orders/O1`]: problem(422, 'validation_failed', {
        fields: { 'lines[1].options[0].personalization.text': 'max' },
      }),
    });
    const { dialog } = await open('O1', saved.number);
    expect(line(dialog, '1')).toBeInTheDocument();
    await save(user, dialog);
    const option = await within(dialog).findByRole('group', { name: 'Ligne 2.1' });
    expect(within(option).getByText('Valeur trop longue.')).toBeInTheDocument();
    const row = within(dialog).getByRole('row', { name: /Marquage dos/ });
    expect(within(row).getByText('À corriger')).toBeInTheDocument();
  });

  describe('change of article', () => {
    const refusing = product({
      id: 'P9',
      name: 'Affiche',
      sku: 'AFF',
      variants: [],
      variant_axes: [],
    });
    const two = order({ lines: saved.lines.slice(0, 2) });
    const routes = {
      ...base,
      [`GET ${B}/products`]: page([refusing]),
      [`GET ${B}/products/P9`]: refusing,
      [`GET ${B}/products/P9/configuration`]: { fields: [], option_groups: [] },
      [`GET ${B}/orders/O1`]: two,
      [`PUT ${B}/orders/O1`]: two,
    };
    const sent = (api: ReturnType<typeof mockApi>) => bodyOf(api.find(`PUT ${B}/orders/O1`)[0]);

    it('drops the options the new article refuses, says so and puts them back', async () => {
      const user = userEvent.setup();
      const api = mockApi(routes);
      const { dialog } = await open('O1', two.number);
      await within(dialog).findByRole('region', { name: /^Finitions/ });
      const picker = within(dialog).getByRole('combobox', { name: /Produit du catalogue/ });
      await user.clear(picker);
      await pickAsync(user, /Produit du catalogue/, 'affi', /Affiche/, dialog);
      expect(await within(dialog).findByText(/ne l'accepte pas : Marquage dos/)).toBeVisible();
      expect(within(dialog).queryByRole('group', { name: 'Ligne 1.1' })).toBeNull();
      await user.click(within(dialog).getByRole('button', { name: "Remettre l'ancien article" }));
      expect(await within(dialog).findByRole('group', { name: 'Ligne 1.1' })).toBeInTheDocument();
      await save(user, dialog);
      await waitFor(() => expect(api.find(`PUT ${B}/orders/O1`)).toHaveLength(1));
      expect(sent(api).lines).toMatchObject([{ product_id: 'P1', options: [{ id: 'L2' }] }]);
    });

    it('leaves neither option nor personalisation on a line without article', async () => {
      const user = userEvent.setup();
      const files = [stored('F1')];
      const [first, option] = two.lines;
      if (!first || !option) throw new Error('no lines');
      const personalization = [{ key: 'design', label: 'Visuel', type: 'image' as const, files }];
      const filled = { ...two, lines: [{ ...first, personalization }, option] };
      const api = mockApi({ ...routes, [`GET ${B}/orders/O1`]: filled });
      const { dialog } = await open('O1', two.number);
      await within(dialog).findByRole('region', { name: /^Finitions/ });
      await user.click(within(dialog).getByRole('button', { name: /^Retirer le produit/ }));
      expect(await within(dialog).findByText(/dépendait de l'article : Marquage/)).toBeVisible();
      expect(within(dialog).getByText(/personnalisation de l'ancien article/)).toBeVisible();
      await save(user, dialog);
      await waitFor(() => expect(api.find(`PUT ${B}/orders/O1`)).toHaveLength(1));
      const [line] = sent(api).lines;
      expect(line).toMatchObject({ id: 'L1', description: 'Pull' });
      expect(line?.product_id ?? '').toBe('');
      expect(line?.options ?? []).toEqual([]);
      expect(line?.personalization ?? []).toEqual([]);
    });
  });

  it.each([
    ['lines[1].options', 'Ligne 2', 'Il manque une option obligatoire.'],
    ['lines[1].options[0].personalization.text', 'Ligne 2.1', 'Ce champ est obligatoire.'],
  ])('opens the line of %s when an amendment is refused', async (key, name, message) => {
    const user = userEvent.setup();
    const [first, option, last] = saved.lines;
    const amended = { ...saved, status: 'confirmed' as const, lines: [last, first, option] };
    mockApi({
      ...base,
      [`GET ${B}/orders/O1`]: amended,
      [`PUT ${B}/orders/O1`]: problem(422, 'validation_failed', { fields: { [key]: 'required' } }),
    });
    const { dialog } = await open('O1', saved.number);
    await user.type(within(dialog).getByRole('textbox', { name: /^Motif/ }), 'Ajout');
    await save(user, dialog);
    const group = await within(dialog).findByRole('group', { name });
    expect(await within(group).findByText(message)).toBeInTheDocument();
  });

  it('applies a promotion to an option only', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${B}/orders/O1`]: saved,
      [`PUT ${B}/orders/O1`]: saved,
    });
    const { dialog } = await open('O1', saved.number);
    await chooseOption(user, 'Appliquer une promotion', /Rentrée/);
    await user.click(await within(dialog).findByRole('checkbox', { name: 'Marquage dos' }));
    await save(user, dialog);
    await waitFor(() => expect(api.find(`PUT ${B}/orders/O1`)).toHaveLength(1));
    expect(bodyOf(api.find(`PUT ${B}/orders/O1`)[0]).promotions).toEqual([
      { promotion_id: 'PR1', option_lines: ['0.0'] },
    ]);
  });
});

describe('files of a new order', () => {
  const created = order({
    lines: [orderLine({ id: 'L1' }), orderLine({ id: 'L2' })],
  });

  async function twoLines(user: UserEvent, dialog: HTMLElement) {
    await chooseOption(user, 'Site', 'Paris');
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter une ligne' }));
    await pickAsync(user, 'Produit du catalogue', 'tsh', /T-shirt/, dialog);
    await within(dialog).findByText('Choisir une image');
    const input = dialog.querySelector<HTMLInputElement>('input[type=file]');
    if (!input) throw new Error('no file input');
    await user.upload(input, new File(['png'], 'logo.png', { type: 'image/png' }));
    expect(await within(dialog).findByText('logo.png')).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter une ligne' }));
    await pickAsync(user, 'Produit du catalogue', 'tsh', /T-shirt/, dialog);
    // The same file, without a second upload.
    await chooseOption(user, /Reprendre un fichier/, 'logo.png');
  }

  it('creates the draft once, retries the upload, then saves the references', async () => {
    vi.stubGlobal(
      'URL',
      Object.assign(URL, { createObjectURL: () => 'blob:x', revokeObjectURL: () => {} }),
    );
    const user = userEvent.setup();
    let attempts = 0;
    const api = mockApi({
      ...base,
      [`POST ${B}/orders`]: created,
      [`GET ${B}/orders/O1`]: created,
      [`PUT ${B}/orders/O1`]: created,
      'POST /v1/files': () => (++attempts === 1 ? problem(503, 'unavailable') : stored('F1')),
    });
    const { dialog, router } = await open();
    await twoLines(user, dialog);
    await save(user, dialog);
    expect(
      await within(dialog).findByText(/Le fichier logo.png n'a pas pu être envoyé\. Le brouillon/),
    ).toBeInTheDocument();
    const [first] = api.find(`POST ${B}/orders`);
    expect(bodyOf(first).lines[0]).not.toHaveProperty('personalization');
    expect(api.find(`PUT ${B}/orders/O1`)).toHaveLength(0);

    await save(user, dialog, 'Réessayer');
    await waitFor(() => expect(api.find(`PUT ${B}/orders/O1`)).toHaveLength(1));
    expect(api.find(`POST ${B}/orders`)).toHaveLength(1);
    expect(api.find('POST /v1/files')).toHaveLength(2);
    const form = api.find('POST /v1/files')[1]?.body as FormData;
    expect(form.get('owner')).toBe('atl:sales:paris:order/O1');
    const reference = [{ key: 'design', file_ids: ['F1'] }];
    expect(bodyOf(api.find(`PUT ${B}/orders/O1`)[0]).lines).toMatchObject([
      { id: 'L1', personalization: reference },
      { id: 'L2', personalization: reference },
    ]);
    await waitFor(() => expect(currentSearch(router)).toContain('id=O1'));
  });

  it('copies a personalisation to the lines of the same article', async () => {
    const user = userEvent.setup();
    const design = {
      key: 'design',
      label: 'Visuel',
      type: 'image' as const,
      files: [stored('F1')],
    };
    const twins = order({
      lines: [orderLine({ id: 'L1', personalization: [design] }), orderLine({ id: 'L2' })],
    });
    const api = mockApi({
      ...base,
      [`GET ${B}/orders/O1`]: twins,
      [`PUT ${B}/orders/O1`]: twins,
    });
    const { dialog } = await open('O1', twins.number);
    await user.click(await within(dialog).findByRole('button', { name: /^Copier cette perso/ }));
    await save(user, dialog);
    await waitFor(() => expect(api.find(`PUT ${B}/orders/O1`)).toHaveLength(1));
    expect(bodyOf(api.find(`PUT ${B}/orders/O1`)[0]).lines[1]?.personalization).toEqual([
      { key: 'design', file_ids: ['F1'] },
    ]);
  });
});
