import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem } from '../../test/app';
import { currentSearch, renderWithRouter } from '../../test/router';
import { order, productionItem, productionTask } from '../../test/salesFixtures';
import { OrdersPage } from './OrdersPage';
import { ProductionPage } from './ProductionPage';

vi.setConfig({ testTimeout: 60_000 });
afterEach(() => vi.unstubAllGlobals());

const B = '/v1/sales';
const PERMS = [
  Permissions.salesItemRead,
  Permissions.salesItemUpdate,
  Permissions.salesItemUpdateTask,
  Permissions.salesItemPrint,
];

const progress = {
  items: 20,
  done: 5,
  percent: 25,
  tasks_total: 22,
  tasks: { todo: 15, in_progress: 2, done: 5, skipped: 0, failed: 0 },
};

describe('ProductionPage', () => {
  it('lists the items of an order with their progress', async () => {
    const api = mockApi({
      [`GET ${B}/items`]: page([
        productionItem(),
        productionItem({ id: 'I2', code: 'P-AAAA1111', index: 3, status: 'done' }),
      ]),
      [`GET ${B}/production/progress`]: progress,
    });
    renderWithRouter(<ProductionPage />, {
      url: '/app/sales/production?order=O1',
      permissions: PERMS,
    });
    expect(await screen.findByText('P-7K3QZ0MD')).toBeInTheDocument();
    expect(screen.getByText('Hoodie 2/20')).toBeInTheDocument();
    expect(await screen.findByRole('progressbar')).toHaveAttribute('aria-valuenow', '25');
    expect(api.find(`GET ${B}/items`)[0]?.query.get('order')).toBe('O1');
  });

  it('opens the item that matches a scanned code', async () => {
    const user = userEvent.setup();
    mockApi({
      [`GET ${B}/items`]: page([productionItem()]),
      [`GET ${B}/items/by-code/P-7K3QZ0MD`]: productionItem(),
      [`GET ${B}/items/I1`]: productionItem(),
      [`GET ${B}/items/I1/history`]: {
        items: [
          { id: 'E1', order_id: 'O1', actor: 'U1', action: 'created', at: '2026-12-01T10:00:00Z' },
        ],
      },
    });
    const { router } = renderWithRouter(<ProductionPage />, { permissions: PERMS });
    await user.type(
      await screen.findByRole('textbox', { name: /Scanner ou saisir/ }),
      'P-7K3QZ0MD',
    );
    await user.click(screen.getByRole('button', { name: 'Trouver' }));
    await waitFor(() => expect(currentSearch(router)).toContain('panel=item'));
    const panel = await screen.findByRole('dialog', { name: /Hoodie 2\/20/ });
    expect(await within(panel).findByText('Embroider')).toBeInTheDocument();
    expect(await within(panel).findByText(/Création/)).toBeInTheDocument();
  });

  it('shows an unknown code as an error', async () => {
    const user = userEvent.setup();
    mockApi({
      [`GET ${B}/items`]: page([]),
      [`GET ${B}/items/by-code/P-ZZZZZZZZ`]: problem(404, 'item_not_found'),
    });
    renderWithRouter(<ProductionPage />, { permissions: PERMS });
    await user.type(
      await screen.findByRole('textbox', { name: /Scanner ou saisir/ }),
      'P-ZZZZZZZZ',
    );
    await user.click(screen.getByRole('button', { name: 'Trouver' }));
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });

  it('starts a task from the item slide-out', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}/items`]: page([productionItem()]),
      [`GET ${B}/items/I1`]: productionItem(),
      [`GET ${B}/items/I1/history`]: { items: [] },
      [`POST ${B}/tasks/T1/status`]: productionTask({ status: 'in_progress' }),
    });
    renderWithRouter(<ProductionPage />, {
      url: '/app/sales/production?panel=item&id=I1',
      permissions: PERMS,
    });
    const panel = await screen.findByRole('dialog', { name: /Hoodie 2\/20/ });
    await user.click(await within(panel).findByRole('button', { name: 'Démarrer' }));
    await waitFor(() => expect(api.find(`POST ${B}/tasks/T1/status`)).toHaveLength(1));
    expect(api.find(`POST ${B}/tasks/T1/status`)[0]?.body).toEqual({
      status: 'in_progress',
      cascade: false,
    });
  });

  it('groups the selected items into a batch', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      [`GET ${B}/items`]: page([
        productionItem(),
        productionItem({ id: 'I2', code: 'P-AAAA1111' }),
      ]),
      [`GET ${B}/production/progress`]: progress,
      [`POST ${B}/orders/O1/groups`]: productionItem({ id: 'G1', kind: 'group' }),
    });
    renderWithRouter(<ProductionPage />, {
      url: '/app/sales/production?order=O1',
      permissions: PERMS,
    });
    await screen.findByText('P-AAAA1111');
    for (const box of screen.getAllByRole('checkbox', { name: /Sélectionner/ }).slice(-2)) {
      await user.click(box);
    }
    await user.click(screen.getByRole('button', { name: 'Regrouper dans un lot' }));
    const dialog = await screen.findByRole('dialog');
    await user.type(within(dialog).getByRole('textbox', { name: /Nom du lot/ }), 'Carton 1');
    await user.click(within(dialog).getByRole('button', { name: 'Regrouper dans un lot' }));
    await waitFor(() => expect(api.find(`POST ${B}/orders/O1/groups`)).toHaveLength(1));
    expect(api.find(`POST ${B}/orders/O1/groups`)[0]?.body).toEqual({
      name: 'Carton 1',
      item_ids: ['I1', 'I2'],
    });
  });
});

describe('Order slide-out production actions', () => {
  it('creates the project of a confirmed order', async () => {
    const user = userEvent.setup();
    const o = order({ status: 'confirmed' });
    const api = mockApi({
      [`GET ${B}/orders`]: page([o]),
      [`GET ${B}/orders/O1`]: o,
      [`POST ${B}/orders/O1/project`]: { ...o, status: 'in_production', project_id: 'PR1' },
    });
    renderWithRouter(<OrdersPage />, {
      url: '/app/sales/orders?panel=order&id=O1',
      permissions: [Permissions.salesOrderRead, ...PERMS],
    });
    const panel = await screen.findByRole('dialog', { name: /Commande C-PARIS/ });
    await user.click(await within(panel).findByRole('button', { name: 'Créer le projet' }));
    await waitFor(() => expect(api.find(`POST ${B}/orders/O1/project`)).toHaveLength(1));
  });
});
