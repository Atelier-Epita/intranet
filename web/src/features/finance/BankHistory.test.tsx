import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page } from '../../test/app';
import { account, bankTx, connection, financeBase } from '../../test/financeFixtures';
import { renderWithRouter } from '../../test/router';
import { consentRedirect } from './BankConnections';
import { BankPage } from './BankPage';

vi.setConfig({ testTimeout: 90_000 });

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const soon = new Date(Date.now() + 2 * 86_400_000).toISOString();

const routes = {
  ...financeBase,
  'GET /v1/bank/connections': page([
    connection(),
    connection({
      id: 'CN2',
      name: 'LCL',
      provider: 'enablebanking',
      expires_at: soon,
      institution: { name: 'LCL', country: 'FR' },
    }),
  ]),
  'GET /v1/bank/accounts': page([account]),
  'GET /v1/bank/transactions': page([bankTx]),
};

async function rowAction(user: ReturnType<typeof userEvent.setup>, name: string, action: string) {
  const row = (await screen.findByRole('rowheader', { name: new RegExp(name) })).closest('tr');
  await user.click(within(row as HTMLElement).getByRole('button', { name: 'Actions' }));
  await user.click(await screen.findByRole('menuitem', { name: action }));
}

function render() {
  return renderWithRouter(<BankPage />, {
    url: '/app/finance/bank',
    permissions: [Permissions.accountRead, Permissions.accountManage],
  });
}

describe('bank connection history and renewal', () => {
  it('fetches the history of a connection since a date', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...routes,
      'POST /v1/bank/connections/CN1/backfill': { accounts: 1, imported: 240 },
    });
    render();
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
      ...routes,
      'POST /v1/bank/connections/CN2/reconnect': connection({
        id: 'CN2',
        provider: 'enablebanking',
        auth_url: 'https://bank.example/auth',
      }),
    });
    render();
    await rowAction(user, '^LCL', 'Renouveler le consentement');
    const dialog = await screen.findByRole('dialog', { name: /Renouveler/ });
    await user.click(within(dialog).getByRole('button', { name: 'Renouveler le consentement' }));
    await waitFor(() => expect(go).toHaveBeenCalledWith('https://bank.example/auth'));
    expect(api.find('POST /v1/bank/connections/CN2/reconnect')).toHaveLength(1);
  });
});
