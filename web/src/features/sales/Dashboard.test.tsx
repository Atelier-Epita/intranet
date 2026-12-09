import { screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { DashboardPage } from './DashboardPage';

vi.setConfig({ testTimeout: 60_000 });
afterEach(() => vi.unstubAllGlobals());

const row = {
  order_id: 'O1',
  number: 'C-2026-0001',
  status: 'in_production',
  delivery_date: '2026-12-01',
  late: true,
  blocked: 1,
  items: 3,
  done: 1,
  percent: 33,
  failed_units: 1,
  rework_bp: 3333,
  revenue_cents: 10_000,
  margin_cents: 6_000,
  margin_bp: 6000,
};
const overview = {
  orders: { in_production: 1 },
  progress: {
    items: 3,
    done: 1,
    percent: 33,
    tasks_total: 5,
    tasks: { todo: 2, in_progress: 1, done: 1, failed: 1, skipped: 0 },
  },
  late: 1,
  blocked: 1,
  failed_units: 1,
  units: 3,
  rework_bp: 3333,
  rows: [row],
  workload: [
    { assignee: 'U1', todo: 2, in_progress: 1 },
    { todo: 1, in_progress: 0 },
  ],
  activity: [
    { id: 'E1', order_id: 'O1', actor: 'U1', action: 'failed', at: '2026-12-09T10:00:00Z' },
  ],
};

describe('DashboardPage', () => {
  it('shows the figures, the orders, the workload and the activity', async () => {
    const api = mockApi({ 'GET /v1/sales/dashboard': overview });
    renderWithRouter(<DashboardPage />, { permissions: [Permissions.salesDashboardRead] });
    const link = await screen.findByRole('link', { name: 'C-2026-0001' });
    expect(link).toHaveAttribute('href', expect.stringContaining('order=O1'));
    const cells = within(screen.getByRole('row', { name: /C-2026-0001/ }));
    expect(cells.getByText(/en retard/)).toBeInTheDocument();
    expect(cells.getByText('33%')).toBeInTheDocument();
    expect(screen.getByText('Commandes en retard')).toBeInTheDocument();
    expect(screen.getByText(/2 à faire, 1 en cours/)).toBeInTheDocument();
    expect(screen.getByText('Non assignées')).toBeInTheDocument();
    expect(screen.getByText(/Échec déclaré/)).toBeInTheDocument();
    expect(api.find('GET /v1/sales/dashboard')).toHaveLength(1);
  });

  it('shows an empty state without active order', async () => {
    mockApi({
      'GET /v1/sales/dashboard': {
        ...overview,
        rows: [],
        workload: [],
        activity: [],
        late: 0,
        blocked: 0,
      },
    });
    renderWithRouter(<DashboardPage />, { permissions: [Permissions.salesDashboardRead] });
    expect(await screen.findByText('Aucune commande en cours.')).toBeInTheDocument();
    expect(screen.getByText('Aucune tâche ouverte.')).toBeInTheDocument();
  });
});
