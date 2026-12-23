import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Order } from '../../api/salesTypes';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { financeBase, party } from '../../test/financeFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import {
  CONFIGURATION,
  OPTION_CATEGORIES,
  optionProduct,
  order,
  orderLine,
  product,
  SELLER,
} from '../../test/salesFixtures';
import { OrdersPage } from './OrdersPage';

const B = '/v1/sales';
const PRESETS = '/v1/projects/presets';
const PERMS = [...SELLER, Permissions.customerRead];
const preset = (id: string, purpose: string, position: number, is_default = false) => ({
  id,
  name: id,
  description: `Description ${id}`,
  purpose,
  position,
  is_default,
});

async function open(o: Order, extra: Record<string, unknown> = {}, permissions = PERMS) {
  const api = mockApi({
    ...financeBase,
    'GET /v1/finance/customers/CU1': party({ id: 'CU1', name: 'Judo Club' }),
    [`GET ${B}/orders`]: page([o]),
    [`GET ${B}/orders/O1`]: o,
    [`GET ${B}/products/P1`]: product(),
    [`GET ${B}/products/P2`]: optionProduct(),
    [`GET ${B}/categories`]: page(OPTION_CATEGORIES),
    ...extra,
  });
  const { router, client } = renderWithRouter(<OrdersPage />, {
    url: '/app/sales/orders?panel=order&id=O1',
    permissions,
  });
  return {
    api,
    router,
    client,
    panel: await screen.findByRole('dialog', { name: /Commande C-PARIS/ }),
  };
}

const followed = order({
  status: 'in_production',
  project_id: 'PR1',
  capabilities: { ...order().capabilities, project: false },
  lines: [
    orderLine({
      id: 'L1',
      personalization: [
        {
          key: 'design',
          label: 'Visuel',
          type: 'image',
          files: [{ id: 'F1', name: 'logo.webp', content_type: 'image/webp' }],
        },
      ],
    }),
    orderLine({
      id: 'L2',
      parent_line_id: 'L1',
      kind: 'option',
      description: 'Marquage dos',
      personalization: [{ key: 'text', label: 'Texte', type: 'text', text: 'Judo club' }],
    }),
  ],
  production: {
    items: 4,
    done: 1,
    percent: 25,
    waiting: 2,
    in_progress: 1,
    failed: 0,
    lines: { L1: { items: 2, done: 1 }, L2: { items: 2, done: 0 } },
    updated_at: '2026-12-01T10:00:00Z',
  },
});

describe('order window', () => {
  it('shows the tree, the personalisation and the progress of the project', async () => {
    const { panel, api } = await open(followed, {
      'GET /v1/files/F1/url': { url: 'https://files/F1', variant: 'thumb', expires_at: '' },
    });
    const rows = await within(panel).findAllByRole('row');
    expect(rows.map((r) => r.getAttribute('aria-level'))).toEqual(['1', '2']);
    expect(within(panel).getByText('Judo club')).toBeInTheDocument();
    expect(await within(panel).findByRole('img', { name: 'logo.webp' })).toBeInTheDocument();
    expect(api.find('GET /v1/files/F1/url')).toHaveLength(1);
    expect(within(panel).getByText('25 %')).toBeInTheDocument();
    expect(within(panel).getByText('2 en attente')).toBeInTheDocument();
    expect(within(panel).queryByText(/en échec/)).toBeNull();
    expect(
      within(panel).getByRole('progressbar', { name: 'Avancement de Marquage dos' }),
    ).toHaveAttribute('aria-valuenow', '0');
    const link = within(panel).getByRole('link', { name: 'Ouvrir le projet' });
    expect(link).toHaveAttribute('href', '/app/projects?panel=project&id=PR1&tab=production');
    expect(within(panel).queryByRole('button', { name: /Synchroniser la production/ })).toBeNull();
  });

  it('says what keeps a finished production from being ready', async () => {
    const production = { ...followed.production, percent: 100, blocked: 1, open_tasks: 3 };
    const { panel } = await open({ ...followed, production } as Order);
    expect(await within(panel).findByText('1 bloqué')).toBeInTheDocument();
    expect(within(panel).getByText('3 tâches à terminer')).toBeInTheDocument();
  });

  it('hides the project from the users who cannot open it', async () => {
    const { panel } = await open(followed, {}, [Permissions.salesOrderRead]);
    expect(await within(panel).findByText('25 %')).toBeInTheDocument();
    expect(within(panel).queryByRole('link', { name: 'Ouvrir le projet' })).toBeNull();
    expect(within(panel).queryByRole('button', { name: 'Achats et marge' })).toBeNull();
  });

  it('lists what is missing on a draft and opens the line', async () => {
    const user = userEvent.setup();
    const draft = order({
      customer_id: '',
      lines: [orderLine(), orderLine({ id: 'L9', description: 'Veste' })],
    });
    const { panel, router } = await open(draft, {
      [`GET ${B}/products/P1/configuration`]: CONFIGURATION,
    });
    expect(await within(panel).findAllByText('Visuel, Finitions')).toHaveLength(2);
    expect(within(panel).getByRole('button', { name: 'Confirmer' })).toBeDisabled();
    await user.click(within(panel).getByRole('button', { name: 'Ligne 2 · Veste' }));
    await waitFor(() => expect(currentSearch(router)).toContain('line=L9'));
    const editor = await screen.findByRole('dialog', { name: draft.number });
    expect(await within(editor).findByRole('group', { name: 'Ligne 2' })).toBeInTheDocument();
  });

  it('shows what the server refuses at the confirmation', async () => {
    const user = userEvent.setup();
    const { panel } = await open(order(), {
      [`POST ${B}/orders/O1/status`]: problem(422, 'validation_failed', {
        fields: { 'lines[0].options': 'required' },
      }),
    });
    await user.click(await within(panel).findByRole('button', { name: 'Confirmer' }));
    const confirm = await screen.findByRole('dialog', { name: /^Confirmer la commande/ });
    await user.click(within(confirm).getByRole('button', { name: 'Confirmer' }));
    expect(await within(confirm).findByRole('alert')).toBeInTheDocument();
    await user.click(within(confirm).getByRole('button', { name: 'Annuler' }));
    expect(await within(panel).findByText('Il manque une option obligatoire.')).toBeInTheDocument();
  });
});

describe('project of an order', () => {
  it('offers the presets made for sales first', async () => {
    const user = userEvent.setup();
    const { api, client, panel } = await open(order({ status: 'confirmed' }), {
      [`GET ${PRESETS}`]: page([
        preset('Atelier', 'general', 0, true),
        preset('Vente rapide', 'sales', 2),
        preset('Vente', 'sales', 1, true),
      ]),
      [`POST ${B}/orders/O1/project`]: followed,
    });
    await user.click(await within(panel).findByRole('button', { name: 'Créer le projet' }));
    const dialog = await screen.findByRole('dialog', { name: 'Créer le projet' });
    expect(await within(dialog).findByText('Description Vente')).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: /Modèle de projet/ }));
    const names = (await screen.findAllByRole('option')).map((o) => o.textContent);
    expect(names).toEqual(['Vente', 'Vente rapide', 'Atelier']);
    await user.click(screen.getByRole('option', { name: 'Vente rapide' }));
    // The list of projects read before has to be read again.
    client.setQueryData(['projects', 'list'], []);
    await user.click(within(dialog).getByRole('button', { name: 'Créer le projet' }));
    await waitFor(() =>
      expect(api.find(`POST ${B}/orders/O1/project`)[0]?.body).toEqual({
        preset_id: 'Vente rapide',
      }),
    );
    await waitFor(() =>
      expect(client.getQueryState(['projects', 'list'])?.isInvalidated).toBe(true),
    );
  });

  it('uses the default preset when they cannot be read', async () => {
    const user = userEvent.setup();
    const { api, panel } = await open(order({ status: 'confirmed' }), {
      [`GET ${PRESETS}`]: problem(403, 'forbidden'),
      [`POST ${B}/orders/O1/project`]: followed,
    });
    await user.click(await within(panel).findByRole('button', { name: 'Créer le projet' }));
    const dialog = await screen.findByRole('dialog', { name: 'Créer le projet' });
    expect(await within(dialog).findByText(/modèle de vente par défaut/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Créer le projet' }));
    await waitFor(() => expect(api.find(`POST ${B}/orders/O1/project`)[0]?.body).toEqual({}));
  });
});

describe('purchases and margin', () => {
  it('shows the margin, the linked purchases and hides the items', async () => {
    const user = userEvent.setup();
    const { panel, router } = await open(followed, {
      [`GET ${B}/orders/O1/margin`]: {
        revenue_cents: 10000,
        purchases_cents: 4000,
        margin_cents: 6000,
        margin_bp: 6000,
        units: 10,
        failed_units: 1,
        rework_bp: 1000,
        links: 1,
        pending: 0,
      },
      [`GET ${B}/orders/O1/trace`]: {
        order_id: 'O1',
        items_hidden: true,
        documents: [],
        lines: [],
        unassigned: [],
      },
      [`GET ${B}/orders/O1/purchases`]: {
        items: [
          {
            id: 'L1',
            order_id: 'O1',
            kind: 'purchase',
            ref_id: 'PU1',
            title: 'Sweats vierges',
            status: 'approved',
            amount_cents: 4000,
            created_at: '2026-12-01T10:00:00Z',
          },
        ],
      },
      'GET /v1/finance/purchases': page([]),
    });
    await user.click(await within(panel).findByRole('button', { name: 'Achats et marge' }));
    const dialog = await screen.findByRole('dialog', { name: 'Achats et marge' });
    expect(await within(dialog).findByText('Sweats vierges')).toBeInTheDocument();
    expect(await within(dialog).findByText(/60\s*%/)).toBeInTheDocument();
    expect(await within(dialog).findByText(/détail des articles est réservé/)).toBeInTheDocument();
    expect(within(dialog).getByRole('button', { name: 'Délier' })).toBeInTheDocument();
    await user.keyboard('{Escape}');
    await waitFor(() => expect(currentSearch(router)).not.toContain('purchases'));
    expect(currentSearch(router)).toContain('id=O1');
  });
});
