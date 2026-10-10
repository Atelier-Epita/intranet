import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page } from '../../test/app';
import { budget, expense, financeBase, issued, purchase, quote } from '../../test/financeFixtures';
import { renderWithRouter } from '../../test/router';
import { capable } from './access';
import { BudgetsPage } from './BudgetsPage';
import { ExpensesPage } from './ExpensesPage';
import { InvoicesPage } from './InvoicesPage';
import { PurchasesPage } from './PurchasesPage';
import { QuotesPage } from './QuotesPage';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const empty = {
  'GET /v1/finance/quotes': page([]),
  'GET /v1/finance/invoices': page([]),
  'GET /v1/finance/purchases': page([]),
  'GET /v1/finance/expenses': page([]),
};

describe('server capabilities', () => {
  it('take precedence over the permission fallback', () => {
    expect(capable({}, 'edit', true)).toBe(true);
    expect(capable({ capabilities: {} }, 'edit', true)).toBe(false);
    expect(capable({ capabilities: { edit: true } }, 'edit', false)).toBe(true);
  });

  it('hide quote actions the caller may not perform despite permissions', async () => {
    mockApi({
      ...financeBase,
      ...empty,
      'GET /v1/finance/quotes/Q1': quote({
        customer_id: undefined,
        capabilities: { edit: false, delete: false, change_status: false, convert: false },
      }),
    });
    renderWithRouter(<QuotesPage />, {
      url: '/app/finance/quotes?panel=quote&id=Q1',
      permissions: [Permissions.quoteRead, Permissions.quoteUpdate, Permissions.quoteDelete],
    });
    expect(await screen.findByText('Découpe laser')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Marquer comme envoyé' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Supprimer' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Modifier' })).not.toBeInTheDocument();
  });

  it('show purchase actions granted by the server', async () => {
    mockApi({
      ...financeBase,
      ...empty,
      'GET /v1/finance/purchases/PU1': purchase({
        status: 'ordered',
        capabilities: { receive: true, cancel: false },
      }),
    });
    renderWithRouter(<PurchasesPage />, {
      url: '/app/finance/purchases?panel=purchase&id=PU1',
      permissions: [Permissions.purchaseRead],
    });
    expect(
      await screen.findByRole('button', { name: 'Enregistrer une réception' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: "Annuler l'achat" })).not.toBeInTheDocument();
  });

  it('gate invoice credit notes', async () => {
    mockApi({
      ...financeBase,
      ...empty,
      'GET /v1/finance/invoices/I1': issued({
        customer_id: undefined,
        capabilities: { credit: false, archive: false },
      }),
      'GET /v1/finance/payments': page([]),
    });
    renderWithRouter(<InvoicesPage />, {
      url: '/app/finance/invoices?panel=invoice&id=I1',
      permissions: [Permissions.invoiceRead, Permissions.invoiceCreate],
    });
    expect(await screen.findByText('Découpe laser')).toBeInTheDocument();
    expect(screen.queryByText('Créer un avoir')).not.toBeInTheDocument();
  });

  it('gate expense approval', async () => {
    mockApi({
      ...financeBase,
      ...empty,
      'GET /v1/finance/expenses/E1': expense({
        status: 'submitted',
        requester_id: 'kc-9',
        capabilities: { approve: false, refuse: false },
      }),
    });
    renderWithRouter(<ExpensesPage />, {
      url: '/app/finance/expenses?panel=expense&id=E1',
      permissions: [Permissions.expenseApprove],
    });
    expect(await screen.findByRole('dialog', { name: 'Train Lyon' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Décision' })).not.toBeInTheDocument();
  });

  it('gate budget edit and delete separately', async () => {
    const user = userEvent.setup();
    mockApi({
      ...financeBase,
      'GET /v1/finance/budgets': page([budget({ capabilities: { edit: true, delete: false } })]),
    });
    renderWithRouter(<BudgetsPage />, { permissions: [Permissions.purchaseRead] });
    await user.click(await screen.findByRole('button', { name: 'Actions' }));
    expect(await screen.findByRole('menuitem', { name: 'Modifier' })).toBeInTheDocument();
    expect(screen.queryByRole('menuitem', { name: 'Supprimer' })).not.toBeInTheDocument();
  });
});
