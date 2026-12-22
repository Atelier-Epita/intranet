import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import {
  account,
  bankTx,
  connection,
  financeBase,
  invoice,
  purchase,
  quote,
} from '../../test/financeFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { chooseOption, typeDate } from '../../test/ui';
import { BankCallbackPage, completeConsent } from './BankCallbackPage';
import { consentRedirect } from './BankConnections';
import { BankPage } from './BankPage';
import { ProjectTreasuryTab } from './ProjectTreasuryTab';

const MANAGER = [Permissions.accountRead, Permissions.accountManage];
const soon = new Date(Date.now() + 2 * 86_400_000).toISOString();

const bankRoutes = {
  ...financeBase,
  'GET /v1/bank/connections': page([
    connection({ last_sync_at: '2026-10-01T08:00:00Z' }),
    connection({
      id: 'CN2',
      name: 'LCL',
      provider: 'enablebanking',
      status: 'active',
      expires_at: soon,
      institution: { name: 'LCL', country: 'FR' },
    }),
    connection({
      id: 'CN3',
      name: 'Ancien',
      status: 'error',
      last_sync_error: 'consent',
      expires_at: '2020-01-01T00:00:00Z',
    }),
    connection({ id: 'CN4', name: 'Attente', status: 'pending', auth_url: 'https://bank/auth' }),
  ]),
  'GET /v1/bank/accounts': page([
    account,
    { ...account, id: 'A2', status: 'disconnected' as const },
  ]),
  'GET /v1/bank/transactions': page([bankTx]),
};

/** Opens the row action menu of the connection `name` and picks `action`. */
async function rowAction(user: ReturnType<typeof userEvent.setup>, name: string, action: string) {
  const row = (await screen.findByRole('rowheader', { name: new RegExp(name) })).closest('tr');
  await user.click(within(row as HTMLElement).getByRole('button', { name: 'Actions' }));
  await user.click(await screen.findByRole('menuitem', { name: action }));
}

describe('BankPage', () => {
  it('lists connections with consent warnings, accounts and transactions', async () => {
    const user = userEvent.setup();
    const go = vi.spyOn(consentRedirect, 'go').mockImplementation(() => {});
    const api = mockApi(bankRoutes);
    renderWithRouter(<BankPage />, { url: '/app/finance/bank', permissions: MANAGER });
    expect(await screen.findByText(/Le consentement bancaire expire le/)).toBeInTheDocument();
    expect(screen.getByText(/Renouveler le consentement/)).toBeInTheDocument();
    expect(screen.getByText(/consentement refusé/)).toBeInTheDocument();
    expect(screen.getByText(/refusé les identifiants/)).toBeInTheDocument();
    await rowAction(user, 'Attente', 'Reprendre le consentement');
    expect(go).toHaveBeenCalledWith('https://bank/auth');
    expect(
      (await screen.findAllByText('IBAN masqué, se terminant par •••• 5Z02')).length,
    ).toBeGreaterThan(0);
    expect(screen.getByText('Déconnecté')).toBeInTheDocument();
    expect(await screen.findByText('SNCF')).toBeInTheDocument();
    await chooseOption(user, 'Sens', 'Débits');
    await typeDate(user, 'Période', '2026-01-01');
    await waitFor(() =>
      expect(
        api
          .find('GET /v1/bank/transactions')
          .some(
            (c) => c.query.get('direction') === 'debit' && c.query.get('from') === '2026-01-01',
          ),
      ).toBe(true),
    );
  });

  it('syncs a connection, handles sync_in_progress and disconnects', async () => {
    const user = userEvent.setup();
    let busy = true;
    const api = mockApi({
      ...bankRoutes,
      'POST /v1/bank/connections/CN1/sync': () =>
        busy ? problem(409, 'sync_in_progress') : { accounts: 1, imported: 3 },
      'DELETE /v1/bank/connections/CN1': noContent(),
    });
    renderWithRouter(<BankPage />, { url: '/app/finance/bank', permissions: MANAGER });
    await rowAction(user, 'Compte LCL', 'Synchroniser');
    const sync = await screen.findByRole('dialog', { name: /Synchroniser/ });
    await user.click(within(sync).getByRole('button', { name: 'Synchroniser' }));
    expect(
      await within(sync).findByText(/Une synchronisation est déjà en cours/),
    ).toBeInTheDocument();
    busy = false;
    await user.click(within(sync).getByRole('button', { name: 'Synchroniser' }));
    await waitFor(() => expect(api.find('POST /v1/bank/connections/CN1/sync')).toHaveLength(2));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await rowAction(user, 'Compte LCL', 'Déconnecter');
    const confirm = await screen.findByRole('dialog', { name: 'Déconnecter' });
    await user.click(within(confirm).getByRole('button', { name: 'Déconnecter' }));
    await waitFor(() => expect(api.find('DELETE /v1/bank/connections/CN1')).toHaveLength(1));
  });

  it('fetches the history of a connection since a date', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...bankRoutes,
      'POST /v1/bank/connections/CN1/backfill': { accounts: 1, imported: 240 },
    });
    renderWithRouter(<BankPage />, { url: '/app/finance/bank', permissions: MANAGER });
    await rowAction(user, 'Compte LCL', "Récupérer l'historique");
    const dialog = await screen.findByRole('dialog', { name: /Récupérer l'historique de/ });
    await user.click(within(dialog).getByRole('button', { name: "Récupérer l'historique" }));
    await waitFor(() =>
      expect(api.find('POST /v1/bank/connections/CN1/backfill')[0]?.body).toEqual({
        from: expect.stringMatching(/^\d{4}-\d{2}-\d{2}$/),
      }),
    );
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  });

  it('renews an expiring consent by opening the bank page', async () => {
    const user = userEvent.setup();
    const go = vi.spyOn(consentRedirect, 'go').mockImplementation(() => undefined);
    const api = mockApi({
      ...bankRoutes,
      'POST /v1/bank/connections/CN2/reconnect': connection({
        id: 'CN2',
        provider: 'enablebanking',
        auth_url: 'https://bank.example/auth',
      }),
    });
    renderWithRouter(<BankPage />, { url: '/app/finance/bank', permissions: MANAGER });
    await rowAction(user, '^LCL', 'Renouveler le consentement');
    const dialog = await screen.findByRole('dialog', { name: /Renouveler/ });
    await user.click(within(dialog).getByRole('button', { name: 'Renouveler le consentement' }));
    await waitFor(() => expect(go).toHaveBeenCalledWith('https://bank.example/auth'));
    expect(api.find('POST /v1/bank/connections/CN2/reconnect')).toHaveLength(1);
  });

  it('creates a Wise connection with a password token field', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...bankRoutes,
      'POST /v1/bank/connections': connection({ provider: 'wise' }),
    });
    const { router } = renderWithRouter(<BankPage />, {
      url: '/app/finance/bank',
      permissions: MANAGER,
    });
    await user.click(await screen.findByRole('button', { name: 'Connecter une banque' }));
    expect(currentSearch(router)).toContain('modal=bank-connect');
    const dialog = await screen.findByRole('dialog', { name: 'Connecter une banque' });
    await chooseOption(user, 'Fournisseur de données', 'Wise');
    const token = within(dialog).getByLabelText(/Jeton d'API Wise/, { selector: 'input' });
    expect(token).toHaveAttribute('type', 'password');
    await user.click(within(dialog).getByRole('button', { name: 'Connecter' }));
    expect(within(dialog).getAllByText('Ce champ est obligatoire.').length).toBe(3);
    await user.click(within(dialog).getAllByRole('button', { name: /Site/ })[0] as HTMLElement);
    await user.click(await screen.findByRole('option', { name: 'Paris' }));
    await user.type(within(dialog).getByRole('textbox', { name: 'Nom de la connexion' }), 'Wise');
    await user.type(token, 'secret');
    await user.click(within(dialog).getByRole('button', { name: 'Connecter' }));
    await waitFor(() =>
      expect(api.find('POST /v1/bank/connections')[0]?.body).toEqual({
        site_id: 'paris',
        provider: 'wise',
        name: 'Wise',
        token: 'secret',
      }),
    );
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  });

  it('redirects to the bank for an Enable Banking consent', async () => {
    const user = userEvent.setup();
    const go = vi.spyOn(consentRedirect, 'go').mockImplementation(() => {});
    mockApi({
      ...bankRoutes,
      'POST /v1/bank/connections': connection({
        status: 'pending',
        auth_url: 'https://bank/consent',
      }),
    });
    renderWithRouter(<BankPage />, {
      url: '/app/finance/bank?modal=bank-connect',
      permissions: MANAGER,
    });
    const dialog = await screen.findByRole('dialog', { name: 'Connecter une banque' });
    await chooseOption(user, 'Fournisseur de données', /Enable Banking/);
    expect(within(dialog).getByText(/redirigé vers votre banque/)).toBeInTheDocument();
    await user.click(within(dialog).getAllByRole('button', { name: /Site/ })[0] as HTMLElement);
    await user.click(await screen.findByRole('option', { name: 'Paris' }));
    await user.type(within(dialog).getByRole('textbox', { name: 'Nom de la connexion' }), 'LCL');
    await user.type(within(dialog).getByRole('textbox', { name: 'Banque (ex. LCL)' }), 'LCL');
    await user.click(within(dialog).getByRole('button', { name: 'Connecter' }));
    await waitFor(() => expect(go).toHaveBeenCalledWith('https://bank/consent'));
  });

  it('shows the consent outcome and hides data without the read permission', async () => {
    mockApi(bankRoutes);
    renderWithRouter(<BankPage consent="error" reason="consent_rejected" />, {
      permissions: [Permissions.accountManage],
    });
    expect(
      await screen.findByText(/La connexion bancaire a échoué. Le consentement a été refusé/),
    ).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Transactions' })).not.toBeInTheDocument();
  });

  it('confirms a successful consent', async () => {
    mockApi(bankRoutes);
    renderWithRouter(<BankPage consent="ok" />, { permissions: [Permissions.accountRead] });
    expect(await screen.findByText('La banque est connectée.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Connecter une banque' })).not.toBeInTheDocument();
  });
});

describe('bank consent callback', () => {
  it('completes the consent of the connection encoded in the state', async () => {
    const api = mockApi({ 'GET /v1/bank/connections/CN9/callback': connection({ id: 'CN9' }) });
    const { router } = renderWithRouter(
      <BankCallbackPage params={{ code: 'abc', state: 'CN9.rnd' }} />,
      { url: '/app/finance/bank/callback', permissions: MANAGER },
    );
    expect(await screen.findByRole('status')).toHaveTextContent(
      'Finalisation de la connexion bancaire',
    );
    await waitFor(() => expect(router.state.location.pathname).toBe('/app/finance/bank'));
    expect(currentSearch(router)).toContain('consent=ok');
    const call = api.find('GET /v1/bank/connections/CN9/callback')[0];
    expect(call?.query.get('code')).toBe('abc');
    expect(call?.query.get('state')).toBe('CN9.rnd');
  });

  it('reports refused or invalid consents', async () => {
    mockApi({
      'GET /v1/bank/connections/CN9/callback': (c: { query: URLSearchParams }) =>
        c.query.get('code') === 'bad' ? problem(409, 'authorisation_failed') : connection(),
    });
    expect(await completeConsent({})).toEqual({ consent: 'error', reason: 'authorisation_failed' });
    expect(await completeConsent({ state: 'nodot' })).toEqual({
      consent: 'error',
      reason: 'authorisation_failed',
    });
    expect(await completeConsent({ state: 'CN9.x', code: 'bad' })).toEqual({
      consent: 'error',
      reason: 'authorisation_failed',
    });
    expect(await completeConsent({ state: 'CN9.x', error: 'access_denied' })).toEqual({
      consent: 'error',
      reason: 'consent_rejected',
    });
  });
});

describe('ProjectTreasuryTab', () => {
  it('lists the project quotes, invoices and purchases allowed to the member', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/finance/quotes': page([quote({ project_id: 'p1' })]),
      'GET /v1/finance/invoices': page([invoice({ project_id: 'p1', number: 'F-9' })]),
      'GET /v1/finance/purchases': page([purchase({ project_id: 'p1' })]),
    });
    const { router } = renderWithRouter(<ProjectTreasuryTab projectId="p1" />, {
      url: '/app/projects?panel=project&id=p1&tab=treasury',
      permissions: [Permissions.quoteRead, Permissions.invoiceRead, Permissions.purchaseRequest],
    });
    expect(await screen.findByRole('rowheader', { name: 'D-PARIS-2026-0001' })).toBeInTheDocument();
    expect(await screen.findByRole('rowheader', { name: 'Filament PLA' })).toBeInTheDocument();
    await user.click(await screen.findByRole('rowheader', { name: 'F-9' }));
    expect(api.calls.every((c) => c.query.get('project') === 'p1')).toBe(true);
    await waitFor(() => expect(router.state.location.pathname).toBe('/app/finance/invoices'));
    expect(currentSearch(router)).toContain('panel=invoice');
  });

  it('only shows what the member may read', async () => {
    mockApi({ 'GET /v1/finance/purchases': page([]) });
    renderWithRouter(<ProjectTreasuryTab projectId="p1" />, {
      permissions: [Permissions.purchaseRead],
    });
    expect(await screen.findByText('Aucun achat.')).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Devis' })).not.toBeInTheDocument();
  });
});
