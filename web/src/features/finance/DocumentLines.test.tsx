import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { QuoteInput } from '../../api/financeTypes';
import { Permissions } from '../../lib/permissions';
import { type ApiCall, mockApi, page } from '../../test/app';
import { financeBase, issued, line, quote } from '../../test/financeFixtures';
import { renderWithRouter } from '../../test/router';
import { CONFIGURATION, OPTION_CATEGORIES, optionProduct, product } from '../../test/salesFixtures';
import { chooseOption, pickAsync } from '../../test/ui';
import { InvoicesPage } from './InvoicesPage';
import { QuotesPage } from './QuotesPage';

const S = '/v1/sales';
const Q = '/v1/finance/quotes';
const WRITE = [Permissions.quoteRead, Permissions.quoteCreate, Permissions.quoteUpdate];
const SELLER = [...WRITE, Permissions.salesProductRead];
const catalogue = {
  ...financeBase,
  [`GET ${Q}`]: page([]),
  [`GET ${S}/products`]: ({ query }: ApiCall) =>
    page(query.get('category_id') ? [optionProduct()] : [product()]),
  [`GET ${S}/products/P1`]: product(),
  [`GET ${S}/products/P2`]: optionProduct(),
  [`GET ${S}/products/P1/configuration`]: CONFIGURATION,
  [`GET ${S}/products/P2/configuration`]: { fields: [], option_groups: [] },
  [`GET ${S}/categories`]: page(OPTION_CATEGORIES),
  [`GET ${S}/categories/C1/effective`]: {
    attributes: [],
    option_groups: [],
    fields: [],
    defaults: {},
  },
  [`GET ${S}/categories/C3/effective`]: {
    attributes: [],
    option_groups: [],
    fields: [],
    defaults: {},
  },
};
const PARENT = '01HZZZZZZZZZZZZZZZZZZZZZZ1';
const CHILD = '01HZZZZZZZZZZZZZZZZZZZZZZ2';
const tree = [
  { ...line, id: PARENT, product_id: 'P1', order_line_id: 'OL1', description: 'Pull' },
  {
    ...line,
    id: CHILD,
    parent_id: PARENT,
    product_id: 'P2',
    description: 'Marquage dos',
    personalization: [
      { key: 'text', label: 'Texte', type: 'text' as const, text: 'Judo' },
      {
        key: 'design',
        label: 'Visuel',
        type: 'image' as const,
        files: [{ id: 'F1', name: 'logo.png', content_type: 'image/png' }],
      },
    ],
  },
];

function open(url: string, permissions: string[]) {
  renderWithRouter(<QuotesPage />, { url: `/app/finance/quotes?${url}`, permissions });
}
const designation = (dialog: HTMLElement, n = '1') =>
  within(dialog).getByLabelText(`Désignation, ligne ${n}`);

describe('designation of a line', () => {
  it('suggests the articles, fills the line and offers its options', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...catalogue, [`POST ${Q}`]: quote(), [`GET ${Q}/Q1`]: quote() });
    open('modal=quote-edit&doc=new', SELLER);
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau devis' });
    await chooseOption(user, 'Site', 'Paris');
    await user.type(designation(dialog), 'shirt');
    // The list goes away between two searches: only the one of the whole text is read.
    await waitFor(() => expect(api.find(`GET ${S}/products`).at(-1)?.query.get('q')).toBe('shirt'));
    const list = await within(dialog).findByRole('listbox', { name: 'Articles du catalogue' });
    expect(within(list).getByRole('option', { name: /T-shirt brodé/ })).toBeInTheDocument();
    await user.keyboard('{ArrowDown}{Enter}');
    expect(designation(dialog)).toHaveValue('T-shirt brodé — S');
    expect(within(dialog).getByLabelText('Unité, ligne 1')).toHaveValue('pièce');
    expect(within(dialog).getByLabelText('Prix unitaire HT, ligne 1')).toHaveValue('12,50');
    expect(within(dialog).queryByRole('listbox')).toBeNull();
    const quantity = within(dialog).getByLabelText('Quantité, ligne 1');
    await user.clear(quantity);
    await user.type(quantity, '3');
    await pickAsync(user, 'Ajouter une option', 'marq', /Marquage texte/, dialog);
    expect(await within(dialog).findByLabelText('Quantité, ligne 1.1')).toHaveValue('3');
    await user.clear(quantity);
    await user.type(quantity, '5');
    expect(within(dialog).getByLabelText('Quantité, ligne 1.1')).toHaveValue('5');
    expect(within(dialog).getByText(/Enregistrez d'abord le brouillon/)).toBeInTheDocument();

    await user.click(within(dialog).getByText('Présentation du PDF'));
    await chooseOption(user, 'Options', 'Résumées à la fin', dialog);
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer le brouillon' }));
    await waitFor(() => expect(api.find(`POST ${Q}`)).toHaveLength(1));
    const { lines = [], print } = (api.find(`POST ${Q}`)[0]?.body ?? {}) as Partial<QuoteInput>;
    expect(lines).toMatchObject([
      { product_id: 'P1', unit_price_cents: 1250, quantity: 5000 },
      { product_id: 'P2', parent_id: lines[0]?.id, quantity: 5000 },
    ]);
    expect(print).toEqual({ options: 'summary', personalization: true, images: true });
  });

  it('suggests each variant with its price', async () => {
    const user = userEvent.setup();
    const [small] = product().variants;
    if (!small) throw new Error('no variant');
    const large = { ...small, sku: 'TS-01-L', values: { size: 'L' }, price_delta_cents: 200 };
    const old = { ...small, sku: 'TS-01-XS', values: { size: 'XS' }, active: false };
    mockApi({
      ...catalogue,
      [`GET ${S}/products`]: page([product({ variants: [small, large, old] })]),
    });
    open('modal=quote-edit&doc=new', SELLER);
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau devis' });
    await user.click(designation(dialog));
    const list = await within(dialog).findByRole('listbox');
    const texts = within(list).getAllByRole('option');
    expect(texts).toHaveLength(2);
    expect(texts[1]).toHaveTextContent(/T-shirt brodé — L.*14,50/);
    await user.click(texts[1] as HTMLElement);
    expect(designation(dialog)).toHaveValue('T-shirt brodé — L');
    expect(within(dialog).getByLabelText('Prix unitaire HT, ligne 1')).toHaveValue('14,50');
  });

  it('closes the suggestions with Escape, keeping the form and the free text', async () => {
    const user = userEvent.setup();
    mockApi(catalogue);
    open('modal=quote-edit&doc=new', SELLER);
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau devis' });
    await user.click(designation(dialog));
    await within(dialog).findByRole('listbox');
    await user.keyboard('{Escape}');
    expect(within(dialog).queryByRole('listbox')).toBeNull();
    await user.type(designation(dialog), 'Port');
    expect(designation(dialog)).toHaveValue('Port');
  });

  it('is a plain field without the right to read the catalogue', async () => {
    const user = userEvent.setup();
    const api = mockApi(catalogue);
    open('modal=quote-edit&doc=new', WRITE);
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau devis' });
    await user.type(designation(dialog), 'shirt');
    expect(designation(dialog)).not.toHaveAttribute('aria-autocomplete');
    expect(api.calls.filter((c) => c.path.startsWith(S))).toHaveLength(0);
  });
});

describe('lines coming from an order', () => {
  const draft = quote({
    lines: tree,
    print: { options: 'summary', personalization: true, images: false },
  });

  it('keeps every link when the draft is edited, previewed and saved', async () => {
    vi.stubGlobal(
      'URL',
      Object.assign(URL, { createObjectURL: () => 'blob:x', revokeObjectURL: () => {} }),
    );
    const user = userEvent.setup();
    const pdf = () =>
      new Response(new Blob(['%PDF']), { headers: { 'Content-Type': 'application/pdf' } });
    const api = mockApi({
      ...catalogue,
      [`GET ${Q}/Q1`]: draft,
      [`PATCH ${Q}/Q1`]: draft,
      [`POST ${Q}/preview`]: pdf,
      'POST /v1/files': { id: 'F2', name: 'dos.png', content_type: 'image/webp' },
    });
    open('modal=quote-edit&doc=Q1', SELLER);
    const dialog = await screen.findByRole('dialog', { name: 'Modifier le brouillon de devis' });
    await within(dialog).findByRole('region', { name: /^Finitions/ });
    const text = within(dialog).getByRole('textbox', { name: 'Texte' });
    await user.clear(text);
    await user.type(text, 'Karaté');
    await within(dialog).findByText('Choisir une image');
    const input = dialog.querySelector<HTMLInputElement>('input[type=file]');
    if (!input) throw new Error('no file input');
    await user.upload(input, new File(['png'], 'dos.png', { type: 'image/png' }));
    expect(await within(dialog).findByText('dos.png')).toBeInTheDocument();
    expect((api.find('POST /v1/files')[0]?.body as FormData | undefined)?.get('owner')).toBe(
      'atl:finance:paris:quote/Q1',
    );
    await user.click(within(dialog).getByRole('button', { name: 'Aperçu' }));
    await waitFor(() =>
      expect(api.find(`POST ${Q}/preview`)[0]?.body).toMatchObject({
        id: 'Q1',
        print: { options: 'summary', images: false },
      }),
    );
    const preview = await screen.findByRole('dialog', { name: /Aperçu/ });
    await user.click(within(preview).getAllByRole('button', { name: /Fermer/ })[0] as HTMLElement);
    await user.click(
      await within(dialog).findByRole('button', { name: 'Enregistrer le brouillon' }),
    );
    await waitFor(() => expect(api.find(`PATCH ${Q}/Q1`)).toHaveLength(1));
    expect((api.find(`PATCH ${Q}/Q1`)[0]?.body as QuoteInput | undefined)?.lines).toMatchObject([
      {
        id: PARENT,
        order_line_id: 'OL1',
        personalization: [{ key: 'design', files: [{ id: 'F2' }] }],
      },
      {
        id: CHILD,
        parent_id: PARENT,
        product_id: 'P2',
        personalization: [
          { key: 'text', text: 'Karaté' },
          { key: 'design', files: [{ id: 'F1' }] },
        ],
      },
    ]);
  });

  it('gives a moved option the quantity of its new line', async () => {
    const user = userEvent.setup();
    const [first, option] = tree;
    const lines = [
      { ...first, ...line, id: PARENT, product_id: 'P1', description: 'Pull', quantity: 10_000 },
      { ...option, ...line, id: CHILD, parent_id: PARENT, product_id: 'P2', quantity: 10_000 },
      { ...line, id: `${PARENT.slice(0, -1)}3`, product_id: 'P1', quantity: 2000 },
    ].map((l, i) => ({ ...l, description: ['Pull', 'Marquage dos', 'Veste'][i] ?? '' }));
    const quoted = quote({ lines });
    const api = mockApi({ ...catalogue, [`GET ${Q}/Q1`]: quoted, [`PATCH ${Q}/Q1`]: quoted });
    open('modal=quote-edit&doc=Q1', SELLER);
    const dialog = await screen.findByRole('dialog', { name: 'Modifier le brouillon de devis' });
    await within(dialog).findByRole('region', { name: /^Finitions/ });
    await user.click(within(dialog).getByRole('button', { name: 'Actions de Marquage dos' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Déplacer vers…' }));
    const move = await screen.findByRole('dialog', { name: /Déplacer/ });
    await chooseOption(user, 'Destination', 'Veste', move);
    await user.click(within(move).getByRole('button', { name: 'Déplacer' }));
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer le brouillon' }));
    await waitFor(() => expect(api.find(`PATCH ${Q}/Q1`)).toHaveLength(1));
    const { lines: sent = [] } = (api.find(`PATCH ${Q}/Q1`)[0]?.body ?? {}) as Partial<QuoteInput>;
    expect(sent.map((l) => [l.description, l.quantity])).toEqual([
      ['Pull', 10_000],
      ['Veste', 2000],
      ['Marquage dos', 2000],
    ]);
  });

  it('asks for the layout when downloading a draft', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...catalogue, [`GET ${Q}/Q1`]: draft });
    open('panel=quote&id=Q1', [Permissions.quoteRead]);
    const panel = await screen.findByRole('dialog', { name: /^Devis/ });
    const rows = await within(panel).findAllByRole('row');
    expect(rows.map((r) => r.getAttribute('aria-level'))).toEqual(['1', '2']);
    expect(within(panel).getByText('Judo')).toBeInTheDocument();
    await user.click(within(panel).getByRole('button', { name: 'Télécharger le PDF' }));
    const dialog = await screen.findByRole('dialog', { name: 'Présentation du PDF' });
    await user.click(within(dialog).getByRole('switch', { name: /Personnalisations/ }));
    await user.click(within(dialog).getByRole('button', { name: 'Télécharger le PDF' }));
    await waitFor(() => expect(api.find(`GET ${Q}/Q1/pdf`)).toHaveLength(1));
    expect(Object.fromEntries(api.find(`GET ${Q}/Q1/pdf`)[0]?.query ?? [])).toEqual({
      options: 'summary',
      personalization: 'false',
      images: 'false',
    });
  });

  it('shows the frozen layout of an issued invoice', async () => {
    mockApi({
      ...catalogue,
      'GET /v1/finance/invoices': page([]),
      'GET /v1/finance/invoices/I1': issued({ lines: tree }),
    });
    renderWithRouter(<InvoicesPage />, {
      url: '/app/finance/invoices?panel=invoice&id=I1',
      permissions: [Permissions.invoiceRead],
    });
    expect(await screen.findByText(/^Figée :/)).toBeInTheDocument();
    expect(
      screen.getByText(/Sous chaque article · Personnalisations · Images/),
    ).toBeInTheDocument();
  });
});
