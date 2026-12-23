import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { DashboardPage } from './DashboardPage';

const row = {
  order_id: 'O1',
  project_id: 'PR1',
  number: 'C-2026-0001',
  status: 'in_production',
  delivery_date: '2026-12-01',
  late: true,
  items: 3,
  done: 1,
  percent: 33,
  waiting: 2,
  in_progress: 0,
  failed_units: 1,
  rework_bp: 3333,
  revenue_cents: 10_000,
  margin_cents: 6_000,
  margin_bp: 6000,
};
const overview = {
  orders: { in_production: 1 },
  progress: { items: 3, done: 1, percent: 33, waiting: 2, in_progress: 0, failed_units: 1 },
  late: 1,
  waiting: 2,
  failed_units: 1,
  units: 3,
  rework_bp: 3333,
  rows: [row],
};

describe('DashboardPage', () => {
  it('shows the figures and the orders, linked to their project', async () => {
    const api = mockApi({ 'GET /v1/sales/dashboard': overview });
    renderWithRouter(<DashboardPage />, {
      permissions: [Permissions.salesDashboardRead, Permissions.projectsRead],
    });
    const link = await screen.findByRole('link', { name: 'C-2026-0001' });
    expect(link).toHaveAttribute('href', '/app/sales/orders?panel=order&id=O1');
    expect(screen.getByRole('link', { name: 'Ouvrir le projet de C-2026-0001' })).toHaveAttribute(
      'href',
      '/app/projects?panel=project&id=PR1&tab=production',
    );
    const cells = within(screen.getByRole('row', { name: /C-2026-0001/ }));
    expect(cells.getByText(/en retard/)).toBeInTheDocument();
    expect(cells.getByText('33 %')).toBeInTheDocument();
    expect(cells.getByText('1 / 2')).toBeInTheDocument();
    expect(screen.getByText('Commandes en retard')).toBeInTheDocument();
    expect(screen.getByText('Articles en attente')).toBeInTheDocument();
    expect(api.find('GET /v1/sales/dashboard')).toHaveLength(1);
  });

  it('shows an empty state without active order', async () => {
    mockApi({ 'GET /v1/sales/dashboard': { ...overview, rows: [], late: 0, waiting: 0 } });
    renderWithRouter(<DashboardPage />, { permissions: [Permissions.salesDashboardRead] });
    expect(await screen.findByText('Aucune commande en cours.')).toBeInTheDocument();
  });
});
