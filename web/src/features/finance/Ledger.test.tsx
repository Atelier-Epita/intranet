import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { budget, financeBase, journalEntry } from '../../test/financeFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { chooseOption } from '../../test/ui';
import { AccountingPage } from './AccountingPage';
import { BudgetsPage } from './BudgetsPage';
import { SettingsPage } from './SettingsPage';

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
    const { router } = renderWithRouter(<BudgetsPage />, {
      url: '/app/finance/budgets',
      permissions: [Permissions.budgetManage],
    });
    expect(await screen.findByText('Budget dépassé')).toBeInTheDocument();
    expect(screen.getByText('budget de projet')).toBeInTheDocument();
    const year = screen.getByRole('textbox', { name: 'Exercice' });
    await user.clear(year);
    await user.type(year, '2025');
    await waitFor(() =>
      expect(api.find('GET /v1/finance/budgets').some((c) => c.query.get('year') === '2025')).toBe(
        true,
      ),
    );

    await user.click(screen.getByRole('button', { name: 'Nouveau budget' }));
    expect(currentSearch(router)).toContain('modal=budget');
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau budget' });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getAllByText('Ce champ est obligatoire.').length).toBeGreaterThan(0);
    await chooseOption(user, /Choisir/, 'Paris');
    await user.type(within(dialog).getByRole('textbox', { name: /^Nom/ }), 'Machines');
    await user.type(within(dialog).getByRole('textbox', { name: 'Montant alloué HT' }), '5000');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/budgets')[0]?.body).toMatchObject({
        site_id: 'paris',
        name: 'Machines',
        amount_cents: 500000,
      }),
    );
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());

    await user.click(screen.getByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Modifier' }));
    const edit = await screen.findByRole('dialog', { name: 'Fonctionnement' });
    await user.click(within(edit).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PATCH /v1/finance/budgets/B1')).toHaveLength(1));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());

    await user.click(screen.getByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: /Supprimer le budget/ });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/finance/budgets/B1')).toHaveLength(1));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  });

  it('is read-only for purchase readers', async () => {
    mockApi({ ...financeBase, 'GET /v1/finance/budgets': page([]) });
    renderWithRouter(<BudgetsPage />, { permissions: [Permissions.purchaseRead] });
    expect(await screen.findByText('Aucun budget.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Nouveau budget' })).not.toBeInTheDocument();
  });
});

describe('AccountingPage', () => {
  it('browses the journal and downloads the FEC from its modal', async () => {
    const user = userEvent.setup();
    const createObjectURL = vi.fn(() => 'blob:x');
    vi.stubGlobal('URL', Object.assign(URL, { createObjectURL, revokeObjectURL: vi.fn() }));
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/journal': page([journalEntry]),
      'GET /v1/finance/journal/closing': {
        fiscal_year: 2026,
        end_date: '2026-12-31',
        closable: false,
      },
      'GET /v1/finance/exports/fec': () => new Response('FEC'),
    });
    renderWithRouter(<AccountingPage />, {
      url: '/app/finance/accounting',
      permissions: [Permissions.exportRun],
    });
    expect(await screen.findByText('411000')).toBeInTheDocument();
    await chooseOption(user, 'Journal', /BQ/);
    await waitFor(() =>
      expect(api.find('GET /v1/finance/journal').some((c) => c.query.get('journal') === 'BQ')).toBe(
        true,
      ),
    );
    await user.click(screen.getByRole('button', { name: 'Exporter le FEC' }));
    const dialog = await screen.findByRole('dialog', { name: /FEC/ });
    expect(within(dialog).getByText(/tracé dans le journal d'audit/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: /Télécharger le FEC/ }));
    await waitFor(() => expect(createObjectURL).toHaveBeenCalled());
    expect(api.find('GET /v1/finance/exports/fec')[0]?.query.get('site')).toBe('paris');
  });

  it('closes an ended fiscal year after a warning', async () => {
    const user = userEvent.setup();
    let closed_at: string | undefined;
    const closing = () => ({
      fiscal_year: 2025,
      end_date: '2025-12-31',
      closable: !closed_at,
      closed_at,
    });
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/journal': page([journalEntry]),
      'GET /v1/finance/journal/closing': closing,
      'POST /v1/finance/journal/closing': () => {
        closed_at = '2026-10-02T10:00:00Z';
        return closing();
      },
    });
    renderWithRouter(<AccountingPage />, {
      permissions: [Permissions.exportRun, Permissions.journalClose],
    });
    await user.click(await screen.findByRole('button', { name: /Clôturer l'exercice/ }));
    const dialog = await screen.findByRole('dialog', { name: /Clôturer l'exercice/ });
    expect(within(dialog).getByText(/La clôture est définitive/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: /Clôturer l'exercice/ }));
    expect(await screen.findByText(/Exercice clos le/)).toBeInTheDocument();
    expect(api.find('POST /v1/finance/journal/closing')[0]?.query.get('site')).toBe('paris');
  });

  it('reports a step-up requirement', async () => {
    mockApi({
      ...financeBase,
      'GET /v1/finance/journal': () => problem(403, 'step_up_required'),
      'GET /v1/finance/journal/closing': () => problem(403, 'step_up_required'),
    });
    renderWithRouter(<AccountingPage />, { permissions: [Permissions.exportRun] });
    expect(await screen.findByRole('button', { name: 'Valider mon identité' })).toBeInTheDocument();
  });
});

describe('SettingsPage', () => {
  it('shows, validates and saves the finance settings in a modal', async () => {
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
    renderWithRouter(<SettingsPage />, {
      url: '/app/finance/settings',
      permissions: [Permissions.organizationUpdate],
    });
    expect(await screen.findByText('FR12345678901')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Modifier' }));
    const dialog = await screen.findByRole('dialog');
    expect(
      within(dialog).getByRole('textbox', { name: 'N° de TVA intracommunautaire' }),
    ).toHaveValue('FR12345678901');
    const bank = within(dialog).getAllByRole('textbox', { name: 'Banque' })[0] as HTMLElement;
    await user.type(within(dialog).getByRole('textbox', { name: 'IBAN' }), 'FR76 1234');
    await user.clear(bank);
    await user.type(bank, '51x');
    await user.type(within(dialog).getByRole('textbox', { name: /Mois de début/ }), '13');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getByText('IBAN invalide.')).toBeInTheDocument();
    expect(within(dialog).getByText('Numéro de compte invalide (chiffres).')).toBeInTheDocument();
    await user.clear(within(dialog).getByRole('textbox', { name: /Mois de début/ }));
    await user.clear(within(dialog).getByRole('textbox', { name: 'IBAN' }));
    await user.type(
      within(dialog).getByRole('textbox', { name: 'IBAN' }),
      'fr76 3000 6000 0112 3456 7890 189',
    );
    await user.clear(bank);
    await user.type(bank, '512100');
    await user.type(
      within(dialog).getByRole('textbox', { name: /pénalités de retard/ }),
      '3 fois le taux légal',
    );
    await user.click(within(dialog).getByLabelText('TVA sur les débits'));
    await user.type(
      within(dialog).getByRole('textbox', { name: /Délai de paiement par défaut/ }),
      '30',
    );
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PUT /v1/finance/settings')).toHaveLength(1));
    expect(api.find('PUT /v1/finance/settings')[0]?.body).toMatchObject({
      iban: 'FR7630006000011234567890189',
      vat_on_debits: true,
      payment_terms_days: 30,
      accounts: { bank: '512100' },
    });
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  });
});
