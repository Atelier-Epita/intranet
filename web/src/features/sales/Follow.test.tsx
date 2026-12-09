import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { asset, order, orderLine, productionItem } from '../../test/salesFixtures';
import { ProductionPage } from './ProductionPage';

vi.setConfig({ testTimeout: 60_000 });
afterEach(() => vi.unstubAllGlobals());

const B = '/v1/sales';
const PERMS = [
  Permissions.salesItemRead,
  Permissions.salesItemUpdate,
  Permissions.salesItemReportFailure,
  Permissions.salesOrderUpdate,
  Permissions.salesDashboardRead,
];
const progress = {
  items: 1,
  done: 0,
  percent: 0,
  tasks_total: 1,
  tasks: { todo: 1, in_progress: 0, done: 0, skipped: 0, failed: 0 },
};
const base = {
  [`GET ${B}/items`]: page([productionItem()]),
  [`GET ${B}/items/I1`]: productionItem({ failure_reason: undefined }),
  [`GET ${B}/items/I1/history`]: { items: [] },
  [`GET ${B}/production/progress`]: progress,
};

describe('failure report', () => {
  it('reports a failure and follows the need in the purchasing trace', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`POST ${B}/items/I1/failure`]: {
        item: productionItem({ status: 'failed' }),
        replacement: productionItem({ id: 'I2' }),
        need_id: 'N1',
      },
      [`POST ${B}/orders/O1/purchases`]: { id: 'L1' },
    });
    renderWithRouter(<ProductionPage />, {
      url: '/app/sales/production?order=O1&panel=item&id=I1',
      permissions: PERMS,
    });
    await user.click(await screen.findByRole('button', { name: 'Signaler un échec' }));
    const dialog = await screen.findByRole('dialog', { name: /Échec/ });
    await user.click(within(dialog).getByRole('button', { name: 'Signaler' }));
    expect(api.find(`POST ${B}/items/I1/failure`)).toHaveLength(0);
    await user.type(within(dialog).getByRole('textbox'), 'Fil cassé');
    await user.click(within(dialog).getByRole('checkbox', { name: /Racheter la pièce/ }));
    await user.click(within(dialog).getByRole('button', { name: 'Signaler' }));
    await waitFor(() => expect(api.find(`POST ${B}/items/I1/failure`)).toHaveLength(1));
    expect(api.find(`POST ${B}/items/I1/failure`)[0]?.body).toMatchObject({
      reason: 'Fil cassé',
      replace: true,
      rebuy: true,
    });
    await waitFor(() => expect(api.find(`POST ${B}/orders/O1/purchases`)).toHaveLength(1));
    expect(api.find(`POST ${B}/orders/O1/purchases`)[0]?.body).toMatchObject({
      kind: 'need',
      ref_id: 'N1',
      item_id: 'I2',
    });
  });

  it('hides the action without the permission', async () => {
    mockApi({
      ...base,
      [`GET ${B}/items/I1`]: productionItem({ capabilities: { update: true } }),
    });
    renderWithRouter(<ProductionPage />, {
      url: '/app/sales/production?order=O1&panel=item&id=I1',
      permissions: [Permissions.salesItemRead],
    });
    await screen.findByText('Hoodie 2/20');
    expect(screen.queryByRole('button', { name: 'Signaler un échec' })).toBeNull();
  });
});

describe('designs panel', () => {
  it('attaches a design to a line', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      [`GET ${B}/orders/O1`]: order({ lines: [orderLine({ id: 'L1', product_id: 'P1' })] }),
      [`GET ${B}/products/P1/assets`]: page([asset({ id: 'A1', name: 'Dos club.dst' })]),
      [`GET ${B}/orders/O1/designs`]: { items: [] },
      [`POST ${B}/orders/O1/designs`]: { items: [] },
    });
    renderWithRouter(<ProductionPage />, {
      url: '/app/sales/production?order=O1&panel=designs',
      permissions: PERMS,
    });
    const panel = await screen.findByRole('dialog', { name: 'Designs' });
    expect(await within(panel).findByText('Aucun design rattaché.')).toBeInTheDocument();
    await user.type(within(panel).getByRole('textbox'), 'P-7K3QZ0MD;inconnu.dst');
    await user.click(within(panel).getByRole('button', { name: 'Rattacher la correspondance' }));
    expect(await within(panel).findByText(/Lignes illisibles/)).toBeInTheDocument();
    expect(api.find(`POST ${B}/orders/O1/designs`)).toHaveLength(0);
  });
});

describe('purchases panel', () => {
  it('shows the margin and the linked purchases', async () => {
    mockApi({
      ...base,
      [`GET ${B}/orders/O1`]: order(),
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
      [`GET ${B}/orders/O1/trace`]: { order_id: 'O1', documents: [], lines: [], unassigned: [] },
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
      '/v1/finance/purchases': page([]),
    });
    renderWithRouter(<ProductionPage />, {
      url: '/app/sales/production?order=O1&panel=purchases',
      permissions: PERMS,
    });
    const panel = await screen.findByRole('dialog', { name: 'Achats et marge' });
    expect(await within(panel).findByText('Sweats vierges')).toBeInTheDocument();
    expect(await within(panel).findByText(/60\s*%/)).toBeInTheDocument();
    expect(within(panel).getByRole('button', { name: 'Délier' })).toBeInTheDocument();
  });
});
