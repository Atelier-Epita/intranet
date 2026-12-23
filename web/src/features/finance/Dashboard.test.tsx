import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi } from '../../test/app';
import { renderWithRouter } from '../../test/router';
import { DashboardPage } from './DashboardPage';

const NOTHING = /Aucun chiffre à afficher/;

function setup(charts: object, permissions: string[]) {
  const api = mockApi({
    'GET /v1/finance/summary': {},
    'GET /v1/finance/summary/charts': charts,
    'GET /v1/authz/settings/sites': { items: [] },
  });
  renderWithRouter(<DashboardPage />, { url: '/app/finance', permissions });
  return api;
}

describe('finance dashboard', () => {
  it('shows the cashflow to a member who only reads payments', async () => {
    setup({ cashflow: [{ month: '2026-12', in_cents: 5000, out_cents: 2000 }] }, [
      Permissions.paymentRead,
    ]);
    expect(await screen.findByText(/Solde net/)).toBeInTheDocument();
    expect(screen.queryByText(NOTHING)).toBeNull();
  });

  it('says so when the server returns no section', async () => {
    setup({}, [Permissions.purchaseRead]);
    expect(await screen.findByText(NOTHING)).toBeInTheDocument();
  });
});
