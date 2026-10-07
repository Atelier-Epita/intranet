import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, renderApp } from '../../test/app';
import { budget, expense, financeBase, issued, purchase, quote } from '../../test/financeFixtures';
import { capable } from './access';
import { BudgetsPage } from './BudgetsPage';
import { ExpenseDetailPage } from './ExpenseDetailPage';
import { InvoiceDetailPage } from './InvoiceDetailPage';
import { PurchaseDetailPage } from './PurchaseDetailPage';
import { QuoteDetailPage } from './QuoteDetailPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

describe('server capabilities', () => {
  it('take precedence over the permission fallback', () => {
    expect(capable({}, 'edit', true)).toBe(true);
    expect(capable({ capabilities: {} }, 'edit', true)).toBe(false);
    expect(capable({ capabilities: { edit: true } }, 'edit', false)).toBe(true);
  });

  it('hide quote actions the caller may not perform despite permissions', async () => {
    mockApi({
      ...financeBase,
      'GET /v1/finance/quotes/Q1': quote({
        customer_id: undefined,
        capabilities: { edit: false, delete: false, change_status: false, convert: false },
      }),
    });
    renderApp(<QuoteDetailPage id="Q1" />, {
      permissions: [Permissions.quoteRead, Permissions.quoteUpdate, Permissions.quoteDelete],
    });
    expect(await screen.findByText('Découpe laser')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Marquer comme envoyé' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Supprimer' })).not.toBeInTheDocument();
  });

  it('show purchase actions granted by the server', async () => {
    mockApi({
      ...financeBase,
      'GET /v1/finance/purchases/PU1': purchase({
        status: 'commandee',
        capabilities: { receive: true, cancel: false },
      }),
    });
    renderApp(<PurchaseDetailPage id="PU1" />, { permissions: [Permissions.purchaseRead] });
    expect(
      await screen.findByRole('button', { name: 'Enregistrer une réception' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: "Annuler l'achat" })).not.toBeInTheDocument();
  });

  it('gate invoice credit notes', async () => {
    mockApi({
      ...financeBase,
      'GET /v1/finance/invoices/I1': issued({ capabilities: { credit: false, archive: false } }),
      'GET /v1/finance/payments': page([]),
    });
    renderApp(<InvoiceDetailPage id="I1" />, {
      permissions: [Permissions.invoiceRead, Permissions.invoiceCreate],
    });
    expect(await screen.findByText('Découpe laser')).toBeInTheDocument();
    expect(screen.queryByText('Créer un avoir')).not.toBeInTheDocument();
  });

  it('gate expense approval', async () => {
    mockApi({
      ...financeBase,
      'GET /v1/finance/expenses/E1': expense({
        status: 'soumise',
        requester_id: 'kc-9',
        capabilities: { approve: false, refuse: false },
      }),
    });
    renderApp(<ExpenseDetailPage id="E1" />, { permissions: [Permissions.expenseApprove] });
    expect(await screen.findByText('Train Lyon')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Approuver' })).not.toBeInTheDocument();
  });

  it('gate budget edit and delete separately', async () => {
    mockApi({
      ...financeBase,
      'GET /v1/finance/budgets': page([budget({ capabilities: { edit: true, delete: false } })]),
    });
    renderApp(<BudgetsPage />, { permissions: [Permissions.purchaseRead] });
    expect(await screen.findByRole('button', { name: 'Modifier' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Supprimer' })).not.toBeInTheDocument();
  });
});
