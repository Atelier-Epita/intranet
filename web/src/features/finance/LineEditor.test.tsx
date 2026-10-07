import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, renderApp } from '../../test/app';
import { budget, financeBase } from '../../test/financeFixtures';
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

  it('shows the key figures of the dashboard from one summary call', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/summary': {
        unpaid: { total_cents: 22000, count: 2, overdue_count: 1 },
        approvals: { purchases: 2, expenses: 0 },
        budgets: { fiscal_year: 2026, items: [budget()] },
      },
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
    expect(screen.getByText(/2 factures · 1 en retard/)).toBeInTheDocument();
    expect(screen.getByText('2')).toBeInTheDocument();
    expect(screen.getByText('0')).toBeInTheDocument();
    expect(screen.getByText('Fonctionnement')).toBeInTheDocument();
    expect(api.find('GET /v1/finance/invoices')).toHaveLength(0);
    expect(nbsp(screen.getByText(/engagés sur/).textContent)).toContain(
      '250,00 € engagés sur 1 000,00 € (25 %)',
    );
    await screen.findByRole('option', { name: 'Paris' });
    await user.selectOptions(screen.getByLabelText(/^Site/), 'paris');
    await waitFor(() =>
      expect(api.find('GET /v1/finance/summary').at(-1)?.query.get('site')).toBe('paris'),
    );
  });

  it('omits the sections the summary does not return', async () => {
    mockApi({
      ...financeBase,
      'GET /v1/finance/summary': { budgets: { fiscal_year: 2026, items: [] } },
    });
    renderApp(<DashboardPage />, { permissions: [Permissions.purchaseRead] });
    expect(await screen.findByText('Aucun budget.')).toBeInTheDocument();
    expect(screen.queryByText('Factures impayées')).not.toBeInTheDocument();
  });
});
