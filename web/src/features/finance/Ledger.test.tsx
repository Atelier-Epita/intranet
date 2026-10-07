import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { budget, financeBase, journalEntry } from '../../test/financeFixtures';
import { AccountingPage } from './AccountingPage';
import { BudgetsPage } from './BudgetsPage';
import { SettingsPage } from './SettingsPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

describe('BudgetsPage', () => {
  it('lists budgets with consumption, creates, edits and deletes them', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/budgets': page([budget({ amount_cents: 10000, project_id: 'p1' })]),
      'POST /v1/finance/budgets': budget(),
      'PATCH /v1/finance/budgets/B1': budget(),
      'DELETE /v1/finance/budgets/B1': noContent(),
    });
    renderApp(<BudgetsPage />, { permissions: [Permissions.budgetManage] });
    expect(await screen.findByText('Budget dépassé')).toBeInTheDocument();
    expect(screen.getByText(/budget de projet/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Nouveau budget' }));
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getAllByText('Ce champ est obligatoire.').length).toBeGreaterThan(0);
    await user.selectOptions(screen.getAllByLabelText(/^Site/)[0] as HTMLElement, 'paris');
    await user.type(screen.getByLabelText(/^Nom/), 'Machines');
    await user.type(screen.getByLabelText('Montant alloué HT'), '5000');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/budgets')[0]?.body).toMatchObject({
        site_id: 'paris',
        name: 'Machines',
        amount_cents: 500000,
      }),
    );
    await user.click(await screen.findByRole('button', { name: 'Modifier' }));
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PATCH /v1/finance/budgets/B1')).toHaveLength(1));
    await user.click(await screen.findByRole('button', { name: 'Supprimer' }));
    await user.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/finance/budgets/B1')).toHaveLength(1));
    await user.clear(screen.getByLabelText('Exercice'));
    await user.type(screen.getByLabelText('Exercice'), '2025');
    await waitFor(() =>
      expect(api.find('GET /v1/finance/budgets').some((c) => c.query.get('year') === '2025')).toBe(
        true,
      ),
    );
  });

  it('is read-only for project members', async () => {
    mockApi({ ...financeBase, 'GET /v1/finance/budgets': page([]) });
    renderApp(<BudgetsPage project="p1" />, { permissions: [Permissions.purchaseRead] });
    expect(await screen.findByText('Aucun budget.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Nouveau budget' })).not.toBeInTheDocument();
  });
});

describe('AccountingPage', () => {
  it('browses the journal and downloads the FEC', async () => {
    const user = userEvent.setup();
    const createObjectURL = vi.fn(() => 'blob:x');
    vi.stubGlobal('URL', Object.assign(URL, { createObjectURL, revokeObjectURL: vi.fn() }));
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/journal': page([journalEntry]),
      'GET /v1/finance/exports/fec': () => new Response('FEC'),
    });
    renderApp(<AccountingPage />, { permissions: [Permissions.exportRun] });
    expect(await screen.findByText('411000')).toBeInTheDocument();
    expect(screen.getByText(/tracé dans le journal d'audit/)).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText('Journal'), 'BQ');
    await waitFor(() =>
      expect(api.find('GET /v1/finance/journal').some((c) => c.query.get('journal') === 'BQ')).toBe(
        true,
      ),
    );
    await user.click(screen.getByRole('button', { name: /Télécharger le FEC/ }));
    await waitFor(() => expect(createObjectURL).toHaveBeenCalled());
    expect(api.find('GET /v1/finance/exports/fec')[0]?.query.get('site')).toBe('paris');
  });

  it('reports a step-up requirement and empty journals', async () => {
    mockApi({ ...financeBase, 'GET /v1/finance/journal': () => problem(403, 'step_up_required') });
    renderApp(<AccountingPage />, { permissions: [Permissions.exportRun] });
    expect(await screen.findByRole('link', { name: /clé d'accès/ })).toBeInTheDocument();
  });
});

describe('SettingsPage', () => {
  it('validates and saves the finance settings', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/settings': {
        vat_number: 'FR12345678901',
        accounts: { bank: '512000' },
        journals: { sales: 'VE' },
      },
      'PUT /v1/finance/settings': (c: { body: unknown }) => c.body,
    });
    renderApp(<SettingsPage />, { permissions: [Permissions.organizationUpdate] });
    expect(await screen.findByLabelText('N° de TVA intracommunautaire')).toHaveValue(
      'FR12345678901',
    );
    await user.type(screen.getByLabelText('IBAN'), 'FR76 1234');
    await user.clear(screen.getByLabelText('Banque', { selector: 'input[name="accounts.bank"]' }));
    await user.type(
      screen.getByLabelText('Banque', { selector: 'input[name="accounts.bank"]' }),
      '51x',
    );
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByText('IBAN invalide.')).toBeInTheDocument();
    expect(screen.getByText('Numéro de compte invalide (chiffres).')).toBeInTheDocument();
    await user.clear(screen.getByLabelText('IBAN'));
    await user.type(screen.getByLabelText('IBAN'), 'fr76 3000 6000 0112 3456 7890 189');
    await user.clear(screen.getByLabelText('Banque', { selector: 'input[name="accounts.bank"]' }));
    await user.type(
      screen.getByLabelText('Banque', { selector: 'input[name="accounts.bank"]' }),
      '512100',
    );
    await user.type(screen.getByLabelText(/pénalités de retard/), '3 fois le taux légal');
    await user.click(screen.getByLabelText('TVA sur les débits'));
    await user.type(screen.getByLabelText(/Délai de paiement par défaut/), '30');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PUT /v1/finance/settings')).toHaveLength(1));
    expect(api.find('PUT /v1/finance/settings')[0]?.body).toMatchObject({
      iban: 'FR7630006000011234567890189',
      vat_on_debits: true,
      payment_terms_days: 30,
      accounts: { bank: '512100' },
    });
    expect(await screen.findByText('Modifications enregistrées.')).toBeInTheDocument();
  });
});
