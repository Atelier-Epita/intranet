import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import {
  account,
  bankTx,
  connection,
  financeBase,
  invoice,
  purchase,
  quote,
} from '../../test/financeFixtures';
import { routerMock } from '../../test/routerMock';
import { BankCallbackPage, completeConsent } from './BankCallbackPage';
import { consentRedirect } from './BankConnectionForm';
import { BankPage } from './BankPage';
import { ProjectTreasuryTab } from './ProjectTreasuryTab';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  vi.clearAllMocks();
});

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
    connection({ id: 'CN3', name: 'Ancien', status: 'expired', last_sync_error: 'consent' }),
    connection({ id: 'CN4', name: 'Attente', status: 'pending', auth_url: 'https://bank/auth' }),
  ]),
  'GET /v1/bank/accounts': page([account]),
  'GET /v1/bank/transactions': page([bankTx]),
};

describe('BankPage', () => {
  it('lists connections with consent warnings, accounts and transactions', async () => {
    const user = userEvent.setup();
    const api = mockApi(bankRoutes);
    renderApp(<BankPage />, { permissions: MANAGER });
    expect(await screen.findByText(/Le consentement bancaire expire le/)).toBeInTheDocument();
    expect(screen.getByText(/supprimez puis recréez/)).toBeInTheDocument();
    expect(screen.getByText(/consentement refusé/)).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Reprendre le consentement' })).toHaveAttribute(
      'href',
      'https://bank/auth',
    );
    expect(await screen.findByText('IBAN masqué, se terminant par •••• 5Z02')).toBeInTheDocument();
    expect(await screen.findByText('SNCF')).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText('Sens'), 'debit');
    await user.type(screen.getByLabelText('Du'), '2026-01-01');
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
    renderApp(<BankPage />, { permissions: MANAGER });
    const syncButtons = await screen.findAllByRole('button', { name: 'Synchroniser' });
    await user.click(syncButtons[0] as HTMLElement);
    expect(await screen.findByText(/Une synchronisation est déjà en cours/)).toBeInTheDocument();
    busy = false;
    await user.click(screen.getAllByRole('button', { name: 'Synchroniser' })[0] as HTMLElement);
    expect(
      await screen.findByText('1 compte(s) à jour, 3 nouvelles transactions.'),
    ).toBeInTheDocument();
    await user.click(screen.getAllByRole('button', { name: 'Déconnecter' })[0] as HTMLElement);
    await user.click(screen.getByRole('button', { name: 'Confirmer : Déconnecter' }));
    await waitFor(() => expect(api.find('DELETE /v1/bank/connections/CN1')).toHaveLength(1));
  });

  it('creates a Wise connection with a password token field', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...bankRoutes,
      'POST /v1/bank/connections': connection({ provider: 'wise' }),
    });
    renderApp(<BankPage />, { permissions: MANAGER });
    await user.click(await screen.findByRole('button', { name: 'Connecter une banque' }));
    await user.selectOptions(screen.getByLabelText('Fournisseur de données'), 'wise');
    expect(screen.getByLabelText(/Jeton d'API Wise/)).toHaveAttribute('type', 'password');
    await user.click(screen.getByRole('button', { name: 'Connecter' }));
    expect(screen.getAllByText('Ce champ est obligatoire.').length).toBe(3);
    await user.selectOptions(screen.getAllByLabelText(/^Site/)[0] as HTMLElement, 'paris');
    await user.type(screen.getByLabelText('Nom de la connexion'), 'Wise');
    await user.type(screen.getByLabelText(/Jeton d'API Wise/), 'secret');
    await user.click(screen.getByRole('button', { name: 'Connecter' }));
    await waitFor(() =>
      expect(api.find('POST /v1/bank/connections')[0]?.body).toEqual({
        site_id: 'paris',
        provider: 'wise',
        name: 'Wise',
        token: 'secret',
      }),
    );
    await waitFor(() =>
      expect(screen.queryByLabelText(/Jeton d'API Wise/)).not.toBeInTheDocument(),
    );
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
    renderApp(<BankPage />, { permissions: MANAGER });
    await user.click(await screen.findByRole('button', { name: 'Connecter une banque' }));
    await user.selectOptions(screen.getByLabelText('Fournisseur de données'), 'enablebanking');
    expect(screen.getByText(/redirigé vers votre banque/)).toBeInTheDocument();
    await user.selectOptions(screen.getAllByLabelText(/^Site/)[0] as HTMLElement, 'paris');
    await user.type(screen.getByLabelText('Nom de la connexion'), 'LCL');
    await user.type(screen.getByLabelText('Banque (ex. LCL)'), 'LCL');
    await user.click(screen.getByRole('button', { name: 'Connecter' }));
    await waitFor(() => expect(go).toHaveBeenCalledWith('https://bank/consent'));
  });

  it('shows the consent outcome and hides data without the read permission', async () => {
    mockApi(bankRoutes);
    renderApp(<BankPage consent="error" reason="consent_rejected" />, {
      permissions: [Permissions.accountManage],
    });
    expect(
      await screen.findByText(/La connexion bancaire a échoué. Le consentement a été refusé/),
    ).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Transactions' })).not.toBeInTheDocument();
  });

  it('confirms a successful consent', async () => {
    mockApi(bankRoutes);
    renderApp(<BankPage consent="ok" />, { permissions: [Permissions.accountRead] });
    expect(await screen.findByText('La banque est connectée.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Connecter une banque' })).not.toBeInTheDocument();
  });
});

describe('bank consent callback', () => {
  it('completes the consent of the connection encoded in the state', async () => {
    const api = mockApi({ 'GET /v1/bank/connections/CN9/callback': connection({ id: 'CN9' }) });
    renderApp(<BankCallbackPage params={{ code: 'abc', state: 'CN9.rnd' }} />, {
      permissions: MANAGER,
    });
    expect(screen.getByRole('status')).toHaveTextContent('Finalisation de la connexion bancaire');
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({
        to: '/app/finances/banque',
        search: { consent: 'ok' },
        replace: true,
      }),
    );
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
    const api = mockApi({
      'GET /v1/finance/quotes': page([quote({ project_id: 'p1' })]),
      'GET /v1/finance/invoices': page([invoice({ project_id: 'p1', number: 'F-9' })]),
      'GET /v1/finance/purchases': page([purchase({ project_id: 'p1' })]),
    });
    renderApp(<ProjectTreasuryTab projectId="p1" />, {
      permissions: [Permissions.quoteRead, Permissions.invoiceRead, Permissions.purchaseRequest],
    });
    expect(await screen.findByRole('link', { name: 'D-PARIS-2026-0001' })).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: 'F-9' })).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: 'Filament PLA' })).toBeInTheDocument();
    expect(api.calls.every((c) => c.query.get('project') === 'p1')).toBe(true);
  });

  it('only shows what the member may read', async () => {
    mockApi({ 'GET /v1/finance/purchases': page([]) });
    renderApp(<ProjectTreasuryTab projectId="p1" />, { permissions: [Permissions.purchaseRead] });
    expect(await screen.findByText('Aucun achat.')).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Devis' })).not.toBeInTheDocument();
  });
});
