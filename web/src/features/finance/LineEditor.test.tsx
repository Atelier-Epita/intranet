import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, renderApp } from '../../test/app';
import { budget, financeBase, invoice, purchase, quote } from '../../test/financeFixtures';
import { DashboardPage } from './DashboardPage';
import { FinanceLayout } from './FinanceLayout';
import { LineEditor } from './LineEditor';
import { emptyRow, type LineRow } from './lineRows';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const nbsp = (s: string | null) => (s ?? '').replace(/[  ]/g, ' ');

function Harness({ errors }: { errors?: Record<string, string> }) {
  const [rows, setRows] = useState<LineRow[]>([emptyRow()]);
  return <LineEditor rows={rows} onChange={setRows} errors={errors} />;
}

describe('LineEditor', () => {
  it('updates the line net and the totals preview while typing', async () => {
    const user = userEvent.setup();
    renderApp(<Harness />);
    await user.type(screen.getByLabelText('Désignation, ligne 1'), 'Découpe');
    await user.clear(screen.getByLabelText('Quantité, ligne 1'));
    await user.type(screen.getByLabelText('Quantité, ligne 1'), '2,5');
    await user.type(screen.getByLabelText('Prix unitaire HT, ligne 1'), '10');
    await user.type(screen.getByLabelText('Remise (%), ligne 1'), '10');
    const preview = screen.getByRole('region', { name: 'Aperçu des totaux' });
    expect(
      nbsp(within(preview).getByText('Total HT').nextElementSibling?.textContent ?? null),
    ).toBe('22,50 €');
    expect(
      nbsp(within(preview).getByText('Total TTC').closest('div')?.textContent ?? null),
    ).toContain('27,00 €');

    await user.click(screen.getByRole('button', { name: 'Ajouter une ligne' }));
    await user.selectOptions(screen.getByLabelText('TVA, ligne 2'), '550');
    await user.type(screen.getByLabelText('Prix unitaire HT, ligne 2'), '100');
    expect(within(preview).getByText(/TVA 5,5/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Retirer la ligne 2' }));
    expect(screen.queryByLabelText('TVA, ligne 2')).not.toBeInTheDocument();
  });

  it('shows the server field errors of a line', () => {
    renderApp(<Harness errors={{ 'lines[0].quantity': 'range', lines: 'count' }} />);
    expect(screen.getByLabelText('Quantité, ligne 1')).toHaveAttribute('aria-invalid', 'true');
    expect(screen.getByText('Ajoutez entre 1 et 200 lignes.')).toBeInTheDocument();
  });
});

describe('finance hub', () => {
  it('shows only the sections allowed by the permissions', () => {
    renderApp(<FinanceLayout />, { permissions: [Permissions.quoteRead, Permissions.invoiceRead] });
    const nav = screen.getByRole('navigation', { name: 'Sections des finances' });
    expect(
      within(nav)
        .getAllByRole('link')
        .map((l) => l.textContent),
    ).toEqual(['Tableau', 'Devis', 'Factures', 'Paiements']);
  });

  it('invites members without key figures to pick a section', () => {
    renderApp(<DashboardPage />, { permissions: [Permissions.expenseSubmit] });
    expect(screen.getByText('Choisissez une section dans le menu ci-dessus.')).toBeInTheDocument();
  });

  it('computes the key figures of the dashboard', async () => {
    mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': (c: { query: URLSearchParams }) =>
        c.query.get('status') === 'emise'
          ? page([invoice({ status: 'emise', due_date: '2020-01-01' })], 'next')
          : page([invoice({ status: 'partiellement_payee', paid_cents: 2000 })]),
      'GET /v1/finance/purchases': page([purchase(), purchase({ id: 'PU2' })]),
      'GET /v1/finance/expenses': page([{ ...quote(), requester_id: 'kc-1' }]),
      'GET /v1/finance/budgets': page([budget()]),
    });
    renderApp(<DashboardPage />, {
      permissions: [
        Permissions.invoiceRead,
        Permissions.purchaseApprove,
        Permissions.expenseApprove,
        Permissions.budgetManage,
      ],
    });
    expect(nbsp((await screen.findByText(/^220,00/)).textContent)).toBe('220,00 €');
    expect(screen.getByText(/2 factures\+ · 1 en retard/)).toBeInTheDocument();
    expect(await screen.findByText('2')).toBeInTheDocument();
    expect(await screen.findByText('0')).toBeInTheDocument();
    expect(await screen.findByText('Fonctionnement')).toBeInTheDocument();
    expect(nbsp(screen.getByText(/engagés sur/).textContent)).toContain(
      '250,00 € engagés sur 1 000,00 € (25 %)',
    );
  });
});
