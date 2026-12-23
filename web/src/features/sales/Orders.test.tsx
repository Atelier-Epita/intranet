import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Order } from '../../api/salesTypes';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { financeBase, party } from '../../test/financeFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { category, order, orderLine, product, promotion, SELLER } from '../../test/salesFixtures';
import { chooseOption, pickAsync, popoverClosed, typeDate } from '../../test/ui';
import { OrdersPage } from './OrdersPage';

const B = '/v1/sales';
const PERMS = [...SELLER, Permissions.customerRead];
const box = (scope: HTMLElement, name: string | RegExp) =>
  within(scope).getByRole('textbox', { name });

const base = {
  ...financeBase,
  'GET /v1/finance/customers': page([party({ id: 'CU1', name: 'Judo Club' })]),
  'GET /v1/finance/customers/CU1': party({ id: 'CU1', name: 'Judo Club' }),
  [`GET ${B}/products`]: page([product()]),
  [`GET ${B}/products/P1`]: product(),
  [`GET ${B}/categories`]: page([category()]),
  [`GET ${B}/promotions`]: page([promotion()]),
};

const can = (o: Partial<Record<string, boolean>>) => ({
  edit: false,
  delete: false,
  confirm: false,
  cancel: false,
  advance: false,
  quote: false,
  invoice: false,
  receive: false,
  ...o,
});

describe('OrdersPage list', () => {
  it('lists orders with their customer and filters them', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${B}/orders`]: page([
        order(),
        order({ id: 'O2', number: 'C-LYON-2026-0001', status: 'confirmed', site_id: 'lyon' }),
      ]),
    });
    renderWithRouter(<OrdersPage />, {
      permissions: [Permissions.salesOrderRead, Permissions.customerRead],
    });
    expect(await screen.findByRole('rowheader', { name: /C-PARIS-2026-0001/ })).toBeInTheDocument();
    expect(await screen.findAllByText('Judo Club')).toHaveLength(2);
    expect(screen.getAllByText('30,00 €')).toHaveLength(2);
    expect(screen.queryByRole('button', { name: 'Nouvelle commande' })).not.toBeInTheDocument();
    await user.type(screen.getByRole('searchbox', { name: 'Rechercher une commande' }), 'judo');
    await chooseOption(user, 'Statut', 'Confirmée');
    await waitFor(() =>
      expect(
        api.calls.some((c) => c.query.get('q') === 'judo' && c.query.get('status') === 'confirmed'),
      ).toBe(true),
    );
  });

  it('opens the details of an order', async () => {
    const user = userEvent.setup();
    mockApi({
      ...base,
      [`GET ${B}/orders`]: page([order()]),
      [`GET ${B}/orders/O1`]: order({ notes: 'Livrer au club' }),
    });
    const { router } = renderWithRouter(<OrdersPage />, { permissions: PERMS });
    await user.click(await screen.findByRole('rowheader', { name: /C-PARIS-2026-0001/ }));
    const panel = await screen.findByRole('dialog', { name: 'Commande C-PARIS-2026-0001' });
    expect(await within(panel).findByText('Livrer au club')).toBeInTheDocument();
    expect(within(panel).getByText('T-shirt brodé')).toBeInTheDocument();
    expect(currentSearch(router)).toContain('panel=order');
  });
});

describe('OrdersPage editor', () => {
  it('validates then creates an order with a catalogue line and a promotion', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${B}/orders`]: page([]),
      [`POST ${B}/orders`]: order(),
      [`GET ${B}/orders/O1`]: order(),
    });
    const { router } = renderWithRouter(<OrdersPage />, {
      url: '/app/sales/orders?modal=order-edit&doc=new',
      permissions: PERMS,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle commande' });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getAllByText('Ce champ est obligatoire.').length).toBeGreaterThan(0);
    expect(
      within(dialog).getByText('Ajoutez au moins une ligne à la commande.'),
    ).toBeInTheDocument();

    await chooseOption(user, 'Site', 'Paris');
    await pickAsync(user, 'Client', 'judo', /Judo Club/, dialog);
    await user.type(box(dialog, 'Objet'), 'Club de judo');
    await typeDate(user, 'Livraison souhaitée', '2026-09-01');
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter une ligne' }));
    await pickAsync(user, 'Produit du catalogue', 'tsh', /T-shirt brodé/, dialog);
    await popoverClosed();
    expect(box(dialog, /Prix HT/)).toHaveValue('12,50');
    expect(await within(dialog).findByText('Montant HT : 12,50 €')).toBeInTheDocument();
    await user.clear(box(dialog, /Quantité/));
    await user.type(box(dialog, /Quantité/), '4');
    await user.type(box(dialog, /Remise \(%\)/), '10');
    expect(await within(dialog).findByText('Montant HT : 45,00 €')).toBeInTheDocument();
    await chooseOption(user, 'Appliquer une promotion', /Rentrée/);
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));

    await waitFor(() => expect(api.find(`POST ${B}/orders`)).toHaveLength(1));
    expect(api.find(`POST ${B}/orders`)[0]?.body).toMatchObject({
      site_id: 'paris',
      customer_id: 'CU1',
      subject: 'Club de judo',
      delivery_date: '2026-09-01',
      lines: [
        {
          product_id: 'P1',
          variant_sku: 'TS-01-S',
          quantity: 4,
          discount_bp: 1000,
        },
      ],
      promotions: [{ promotion_id: 'PR1' }],
    });
    const sent = api.find(`POST ${B}/orders`)[0]?.body as { lines: object[] };
    expect(sent.lines[0]).not.toHaveProperty('unit_price_cents');
    expect(sent.lines[0]).not.toHaveProperty('sourcing');
    await waitFor(() => expect(currentSearch(router)).toContain('panel=order'));
    expect(currentSearch(router)).not.toContain('modal');
  });

  it('shows why the server refuses a promotion, next to it', async () => {
    const user = userEvent.setup();
    mockApi({
      ...base,
      [`GET ${B}/orders/O1`]: order(),
      [`GET ${B}/orders`]: page([order()]),
      [`PUT ${B}/orders/O1`]: problem(422, 'validation_failed', {
        fields: { 'promotions[0]': 'min_order' },
      }),
    });
    renderWithRouter(<OrdersPage />, {
      url: '/app/sales/orders?modal=order-edit&doc=O1',
      permissions: PERMS,
    });
    const dialog = await screen.findByRole('dialog', { name: 'C-PARIS-2026-0001' });
    await chooseOption(user, 'Appliquer une promotion', /Rentrée/);
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(
      await within(dialog).findByText("Le montant minimum de commande n'est pas atteint."),
    ).toBeInTheDocument();
  });

  it('adds a free line, shows server field errors and removes the line', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${B}/orders`]: page([]),
      [`POST ${B}/orders`]: problem(422, 'validation_failed', {
        fields: { 'lines[0].quantity': 'below_invoiced' },
      }),
    });
    renderWithRouter(<OrdersPage />, {
      url: '/app/sales/orders?modal=order-edit&doc=new',
      permissions: PERMS,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle commande' });
    await chooseOption(user, 'Site', 'Lyon');
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter une ligne' }));
    await user.type(box(dialog, /Description/), 'Broderie logo');
    await user.type(box(dialog, /Prix HT/), '8,50');
    await chooseOption(user, 'Provenance', 'Fourni par le client');
    expect(box(dialog, /Prix HT/)).toBeDisabled();
    await chooseOption(user, 'Provenance', 'Revendu');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(
      await within(dialog).findByText(/ne peut pas passer sous la quantité déjà facturée/),
    ).toBeInTheDocument();
    const posted = api.find(`POST ${B}/orders`)[0]?.body as { lines: object[] };
    expect(posted.lines[0]).toMatchObject({
      description: 'Broderie logo',
      unit_price_cents: 850,
      vat_rate_bp: 2000,
      sourcing: 'resold',
    });
    await user.click(within(dialog).getByRole('button', { name: 'Supprimer la ligne 1' }));
    expect(
      within(dialog).getByText('Ajoutez au moins une ligne à la commande.'),
    ).toBeInTheDocument();
  });

  it('asks a reason to amend a confirmed order and keeps its lines', async () => {
    const user = userEvent.setup();
    const confirmed = order({
      status: 'confirmed',
      next_status: 'in_production',
      lines: [orderLine({ id: 'L1' })],
    });
    const api = mockApi({
      ...base,
      [`GET ${B}/orders`]: page([confirmed]),
      [`GET ${B}/orders/O1`]: confirmed,
      [`PUT ${B}/orders/O1`]: { ...confirmed, revision: 1 },
    });
    renderWithRouter(<OrdersPage />, {
      url: '/app/sales/orders?panel=order&id=O1&modal=order-edit&doc=O1',
      permissions: PERMS,
    });
    const dialog = await screen.findByRole('dialog', { name: 'C-PARIS-2026-0001' });
    expect(box(dialog, /Quantité/)).toHaveValue('2');
    await user.clear(box(dialog, /Quantité/));
    await user.type(box(dialog, /Quantité/), '5');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(await within(dialog).findByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(box(dialog, /Motif de la modification/), 'Plus de pièces');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`PUT ${B}/orders/O1`)).toHaveLength(1));
    expect(api.find(`PUT ${B}/orders/O1`)[0]?.body).toMatchObject({
      reason: 'Plus de pièces',
      lines: [{ id: 'L1', quantity: 5, product_id: 'P1' }],
    });
  });
});

/** Mocks the API with an order that POST handlers can replace (the panel refetches it). */
function openPanel(
  o = order(),
  extra: Record<string, unknown> = {},
  permissions: string[] = PERMS,
) {
  const server = { order: o };
  const routes = Object.fromEntries(
    Object.entries(extra).map(([key, handler]) => [
      key,
      key.startsWith('POST ')
        ? async (call: unknown) => {
            const out = typeof handler === 'function' ? await handler(call) : handler;
            if (out && typeof out === 'object' && 'lines' in out) server.order = out as Order;
            return out;
          }
        : handler,
    ]),
  );
  const api = mockApi({
    ...base,
    [`GET ${B}/orders`]: () => page([server.order]),
    [`GET ${B}/orders/${o.id}`]: () => server.order,
    ...routes,
  });
  renderWithRouter(<OrdersPage />, {
    url: `/app/sales/orders?panel=order&id=${o.id}`,
    permissions,
  });
  return api;
}

describe('Order details actions', () => {
  it('confirms a draft order after a confirmation', async () => {
    const user = userEvent.setup();
    const api = openPanel(order(), {
      [`POST ${B}/orders/O1/status`]: order({
        status: 'confirmed',
        capabilities: can({ edit: true }),
      }),
    });
    const panel = await screen.findByRole('dialog', { name: /Commande C-PARIS/ });
    await user.click(await within(panel).findByRole('button', { name: 'Confirmer' }));
    const confirm = await screen.findByRole('dialog', {
      name: 'Confirmer la commande C-PARIS-2026-0001 ?',
    });
    await user.click(within(confirm).getByRole('button', { name: 'Confirmer' }));
    await waitFor(() => expect(api.find(`POST ${B}/orders/O1/status`)).toHaveLength(1));
    expect(api.find(`POST ${B}/orders/O1/status`)[0]?.body).toEqual({ status: 'confirmed' });
    await waitFor(() =>
      expect(within(panel).queryByRole('button', { name: 'Confirmer' })).not.toBeInTheDocument(),
    );
  });

  it('advances, cancels and surfaces refusals', async () => {
    const user = userEvent.setup();
    const confirmed = order({
      status: 'confirmed',
      next_status: 'in_production',
      capabilities: can({ advance: true, cancel: true }),
    });
    const api = openPanel(confirmed, {
      [`POST ${B}/orders/O1/status`]: (c: { body: { status: string } }) =>
        c.body.status === 'in_production'
          ? problem(409, 'invalid_transition')
          : { ...confirmed, status: 'cancelled', capabilities: can({}) },
    });
    const panel = await screen.findByRole('dialog', { name: /Commande C-PARIS/ });
    await user.click(await within(panel).findByRole('button', { name: 'Passer en production' }));
    expect(
      await within(panel).findByText(/Ce changement de statut n'est pas possible/),
    ).toBeInTheDocument();
    await user.click(within(panel).getByRole('button', { name: 'Annuler la commande' }));
    const confirm = await screen.findByRole('dialog', {
      name: 'Annuler la commande C-PARIS-2026-0001 ?',
    });
    await user.click(within(confirm).getByRole('button', { name: 'Annuler la commande' }));
    await waitFor(() => expect(api.find(`POST ${B}/orders/O1/status`)).toHaveLength(2));
    expect(api.find(`POST ${B}/orders/O1/status`)[1]?.body).toEqual({ status: 'cancelled' });
  });

  it('generates a quote and lists the documents', async () => {
    const user = userEvent.setup();
    const quoted = order({
      documents: [
        {
          key: 'k1',
          id: 'Q1',
          kind: 'quote',
          number: 'D-0001',
          status: 'draft',
          gross_cents: 3000,
          paid_cents: 0,
          revision: 0,
          deleted: false,
          created_at: '2026-01-02T00:00:00Z',
        },
        {
          key: 'k2',
          kind: 'invoice',
          mode: 'deposit',
          status: 'pending',
          gross_cents: 900,
          paid_cents: 0,
          revision: 0,
          deleted: false,
          created_at: '2026-01-02T00:00:00Z',
        },
        {
          key: 'k3',
          id: 'I1',
          kind: 'invoice',
          mode: 'full',
          number: 'F-0001',
          status: 'issued',
          gross_cents: 3000,
          paid_cents: 1000,
          revision: 0,
          deleted: true,
          created_at: '2026-01-02T00:00:00Z',
        },
      ],
    });
    const api = openPanel(order(), { [`POST ${B}/orders/O1/quote`]: quoted });
    const panel = await screen.findByRole('dialog', { name: /Commande C-PARIS/ });
    expect(
      await within(panel).findByText('Aucun devis ni facture pour le moment.'),
    ).toBeInTheDocument();
    await user.click(within(panel).getByRole('button', { name: 'Générer un devis' }));
    await waitFor(() => expect(api.find(`POST ${B}/orders/O1/quote`)).toHaveLength(1));
    expect(await within(panel).findByText(/Devis · D-0001/)).toBeInTheDocument();
    expect(within(panel).getByText('Création…')).toBeInTheDocument();
    expect(within(panel).getByText(/Facture · Acompte/)).toBeInTheDocument();
    expect(within(panel).queryByText(/F-0001/)).not.toBeInTheDocument();
    expect(within(panel).getAllByRole('button', { name: 'Ouvrir dans Finances' })).toHaveLength(1);
  });

  it('generates a deposit then a delivery invoice', async () => {
    const user = userEvent.setup();
    const two = order({
      status: 'confirmed',
      lines: [
        orderLine({ id: 'L1', quantity: 5, invoiced_quantity: 2 }),
        orderLine({ id: 'L2', description: 'Mug', invoiced_quantity: 2, quantity: 2 }),
      ],
      capabilities: can({ invoice: true }),
    });
    const api = openPanel(two, { [`POST ${B}/orders/O1/invoices`]: two });
    const panel = await screen.findByRole('dialog', { name: /Commande C-PARIS/ });
    await user.click(await within(panel).findByRole('button', { name: 'Générer une facture' }));
    const dialog = await screen.findByRole('dialog', { name: 'Générer une facture' });
    await chooseOption(user, 'Type de facture', 'Acompte');
    await user.clear(box(dialog, /Acompte/));
    await user.type(box(dialog, /Acompte/), '0');
    await user.click(within(dialog).getByRole('button', { name: 'Créer le brouillon' }));
    expect(await within(dialog).findByText(/Pourcentage invalide/)).toBeInTheDocument();
    await user.clear(box(dialog, /Acompte/));
    await user.type(box(dialog, /Acompte/), '30');
    await user.click(within(dialog).getByRole('button', { name: 'Créer le brouillon' }));
    await waitFor(() => expect(api.find(`POST ${B}/orders/O1/invoices`)).toHaveLength(1));
    expect(api.find(`POST ${B}/orders/O1/invoices`)[0]?.body).toEqual({
      mode: 'deposit',
      deposit_bp: 3000,
    });

    await user.click(await within(panel).findByRole('button', { name: 'Générer une facture' }));
    const again = await screen.findByRole('dialog', { name: 'Générer une facture' });
    await chooseOption(user, 'Type de facture', 'Livraison');
    expect(within(again).queryByRole('textbox', { name: /Mug/ })).not.toBeInTheDocument();
    await user.click(within(again).getByRole('button', { name: 'Créer le brouillon' }));
    expect(await within(again).findByText('Indiquez au moins une quantité.')).toBeInTheDocument();
    await user.type(box(again, /T-shirt brodé \(reste 3\)/), '3');
    await user.click(within(again).getByRole('button', { name: 'Créer le brouillon' }));
    await waitFor(() => expect(api.find(`POST ${B}/orders/O1/invoices`)).toHaveLength(2));
    expect(api.find(`POST ${B}/orders/O1/invoices`)[1]?.body).toEqual({
      mode: 'delivery',
      lines: [{ line_id: 'L1', quantity: 3 }],
    });
  });

  it('shows the finance refusal in the invoice dialog and warns about a missing customer', async () => {
    const user = userEvent.setup();
    openPanel(
      order({ status: 'confirmed', customer_id: undefined, capabilities: can({ invoice: true }) }),
      {
        [`POST ${B}/orders/O1/invoices`]: problem(409, 'finance_rejected'),
      },
    );
    const panel = await screen.findByRole('dialog', { name: /Commande C-PARIS/ });
    await user.click(await within(panel).findByRole('button', { name: 'Générer une facture' }));
    const dialog = await screen.findByRole('dialog', { name: 'Générer une facture' });
    expect(
      within(dialog).getByText("Choisissez d'abord un client sur la commande."),
    ).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Créer le brouillon' }));
    expect(await within(dialog).findByText(/Finances a refusé le document/)).toBeInTheDocument();
  });

  it('records the receipt of a customer-supplied line', async () => {
    const user = userEvent.setup();
    const supplied = order({
      status: 'confirmed',
      lines: [
        orderLine({
          sourcing: 'customer_supplied',
          unit_price_cents: 0,
          net_cents: 0,
          quantity: 3,
        }),
      ],
      capabilities: can({ receive: true }),
    });
    const api = openPanel(supplied, {
      [`POST ${B}/orders/O1/lines/L1/receipt`]: {
        ...supplied,
        lines: [orderLine({ sourcing: 'customer_supplied', quantity: 3, received_quantity: 3 })],
      },
    });
    const panel = await screen.findByRole('dialog', { name: /Commande C-PARIS/ });
    await user.click(
      await within(panel).findByRole('button', { name: 'Réception de T-shirt brodé' }),
    );
    const dialog = await screen.findByRole('dialog', { name: 'Réception de T-shirt brodé' });
    await user.clear(box(dialog, /Quantité reçue/));
    await user.type(box(dialog, /Quantité reçue/), 'x');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(
      await within(dialog).findByText(/Nombre entier attendu, à partir de 1/),
    ).toBeInTheDocument();
    await user.clear(box(dialog, /Quantité reçue/));
    await user.type(box(dialog, /Quantité reçue/), '3');
    await user.type(box(dialog, 'Notes de réception'), 'Deux rayés');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find(`POST ${B}/orders/O1/lines/L1/receipt`)).toHaveLength(1));
    expect(api.find(`POST ${B}/orders/O1/lines/L1/receipt`)[0]?.body).toEqual({
      received_quantity: 3,
      notes: 'Deux rayés',
      file_ids: [],
    });
    expect(await within(panel).findByText('Reçu : 3 / 3')).toBeInTheDocument();
  });

  it('deletes a draft order', async () => {
    const user = userEvent.setup();
    const api = openPanel(order({ capabilities: can({ delete: true }) }), {
      [`DELETE ${B}/orders/O1`]: noContent(),
    });
    const panel = await screen.findByRole('dialog', { name: /Commande C-PARIS/ });
    await user.click(await within(panel).findByRole('button', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', {
      name: 'Supprimer le brouillon C-PARIS-2026-0001 ?',
    });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find(`DELETE ${B}/orders/O1`)).toHaveLength(1));
  });

  it('lists the revisions, promotions and read-only state of a confirmed order', async () => {
    const o = order({
      status: 'confirmed',
      revision: 1,
      capabilities: can({}),
      promotions: [
        {
          promotion_id: 'PR1',
          name: 'Rentrée',
          code: 'RENTREE',
          kind: 'percent',
          value: 1000,
          scope: 'order',
          stacking: 'cumulative',
          min_order_cents: 0,
          cents: 250,
          allocations: [],
        },
      ],
    });
    openPanel(
      o,
      {
        [`GET ${B}/orders/O1/revisions`]: {
          items: [
            {
              id: 'R1',
              order_id: 'O1',
              revision: 1,
              reason: 'Ajout de pièces',
              order: order(),
              created_by: 'kc-1',
              created_at: '2026-01-05T10:00:00Z',
            },
          ],
        },
      },
      [Permissions.salesOrderRead],
    );
    const panel = await screen.findByRole('dialog', { name: /Commande C-PARIS/ });
    expect(await within(panel).findByText('Ajout de pièces')).toBeInTheDocument();
    expect(within(panel).getByText('Révision 1')).toBeInTheDocument();
    expect(within(panel).getByText('−2,50 €')).toBeInTheDocument();
    expect(within(panel).queryByRole('button', { name: 'Modifier' })).not.toBeInTheDocument();
    expect(
      within(panel).queryByRole('button', { name: 'Générer un devis' }),
    ).not.toBeInTheDocument();
  });
});
