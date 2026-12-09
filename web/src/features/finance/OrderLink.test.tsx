import { screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page } from '../../test/app';
import { financeBase, party, quote, TREASURER } from '../../test/financeFixtures';
import { renderWithRouter } from '../../test/router';
import { QuotesPage } from './QuotesPage';

vi.setConfig({ testTimeout: 90_000 });

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

function open(permissions: string[]) {
  mockApi({
    ...financeBase,
    'GET /v1/finance/quotes': page([quote()]),
    'GET /v1/finance/quotes/Q1': quote({ order_id: 'O1' }),
    'GET /v1/finance/customers/C1': party(),
  });
  renderWithRouter(<QuotesPage />, { url: '/app/finance/quotes?panel=quote&id=Q1', permissions });
}

describe('documents generated from a sales order', () => {
  it('links the quote to its order', async () => {
    open([...TREASURER, Permissions.salesOrderRead]);
    const panel = await screen.findByRole('dialog', { name: /Devis/ });
    const link = await within(panel).findByRole('link', { name: 'Voir la commande' });
    expect(link.getAttribute('href')).toContain('/app/sales/orders');
    expect(link.getAttribute('href')).toContain('id=O1');
  });

  it('hides the link without the right to read orders', async () => {
    open(TREASURER);
    const panel = await screen.findByRole('dialog', { name: /Devis/ });
    await within(panel).findByText('EPITA');
    expect(within(panel).queryByRole('link', { name: 'Voir la commande' })).not.toBeInTheDocument();
  });
});
