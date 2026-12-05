import { screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page } from '../../test/app';
import { financeBase, issued } from '../../test/financeFixtures';
import { renderWithRouter } from '../../test/router';
import { InvoicesPage } from './InvoicesPage';

vi.setConfig({ testTimeout: 90_000 });

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

describe('provisionally paid invoices', () => {
  it('flags invoices settled by unconfirmed bank matches and keeps them out of the overdue ones', async () => {
    const gross = issued().totals?.gross_cents ?? 0;
    mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': page([
        issued({ due_date: '2020-01-01', provisional_paid_cents: gross }),
        issued({
          id: 'I2',
          number: 'F-PARIS-2026-0002',
          due_date: '2999-01-01',
          provisional_paid_cents: 1000,
        }),
        issued({ id: 'I3', number: 'F-PARIS-2026-0003', due_date: '2999-01-01' }),
      ]),
    });
    renderWithRouter(<InvoicesPage />, {
      url: '/app/finance/invoices',
      permissions: [Permissions.invoiceRead],
    });
    expect(await screen.findByText('Payée (à confirmer)')).toBeInTheDocument();
    expect(screen.getByText('Partiellement payée (à confirmer)')).toBeInTheDocument();
    const plain = (await screen.findByRole('rowheader', { name: 'F-PARIS-2026-0003' })).closest(
      'tr',
    );
    expect(within(plain as HTMLElement).getByText('Émise')).toBeInTheDocument();
    expect(screen.queryByText('En retard')).not.toBeInTheDocument();
  });
});
