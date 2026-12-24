import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import {
  expense,
  financeBase,
  issued,
  matchTx,
  payment,
  purchase,
  TREASURER,
} from '../../test/financeFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { chooseOption } from '../../test/ui';
import { PaymentsPage } from './PaymentsPage';

const candidates = {
  'GET /v1/finance/invoices': (c: { query: URLSearchParams }) =>
    page(
      c.query.get('status') === 'issued,partially_paid' && c.query.get('q') !== 'zzz'
        ? [issued(), issued({ id: 'I2', number: 'F-2' })]
        : [],
    ),
  'GET /v1/finance/purchases': page([
    purchase({ status: 'invoiced', supplier_invoice_ref: 'FA-9' }),
  ]),
  'GET /v1/finance/expenses': page([expense({ status: 'approved' })]),
};

/** Picks an option of the n-th select whose name contains `label`. */
async function pickNth(
  user: ReturnType<typeof userEvent.setup>,
  label: RegExp,
  n: number,
  option: RegExp,
) {
  const buttons = await screen.findAllByRole('button', { name: label });
  await user.click(buttons[n] as HTMLElement);
  await user.click(await screen.findByRole('option', { name: option }));
}

describe('PaymentsPage', () => {
  it('shows the history of the first site for readers only', async () => {
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/payments': page([payment({ reference: 'VIR-1' })]),
    });
    renderWithRouter(<PaymentsPage />, { permissions: [Permissions.paymentRead] });
    expect(await screen.findByText('VIR-1')).toBeInTheDocument();
    expect(api.find('GET /v1/finance/payments')[0]?.query.get('site')).toBe('paris');
    expect(screen.getByText('Virement')).toBeInTheDocument();
    expect(
      screen.queryByRole('button', { name: 'Enregistrer un paiement' }),
    ).not.toBeInTheDocument();
    expect(screen.queryByRole('tab', { name: 'Rapprochement bancaire' })).not.toBeInTheDocument();
  });

  it('drops the order and the status of a tab when changing tab', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/payments': page([payment()]),
      'GET /v1/finance/bank-transactions': page([]),
      'GET /v1/finance/transaction-categories': page([]),
    });
    const { router } = renderWithRouter(<PaymentsPage />, {
      url: '/?site=paris&sort=method',
      permissions: TREASURER,
    });
    await user.click(await screen.findByRole('tab', { name: 'Rapprochement bancaire' }));
    await waitFor(() => expect(currentSearch(router)).toBe('?site=paris&tab=match'));
    await waitFor(() =>
      expect(api.find('GET /v1/finance/bank-transactions').at(-1)?.query.get('sort')).toBe('-date'),
    );
  });

  it('records a grouped SumUp payout that must balance with the fees', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      ...candidates,
      'GET /v1/finance/payments': page([]),
      'POST /v1/finance/payments': payment(),
    });
    renderWithRouter(<PaymentsPage />, {
      url: '/app/finance/payments',
      permissions: [Permissions.paymentRecord, Permissions.paymentRead],
    });
    await user.click(await screen.findByRole('button', { name: 'Versements SumUp' }));
    const dialog = await screen.findByRole('dialog', { name: 'Versements SumUp' });
    expect(within(dialog).getByRole('button', { name: /Moyen de paiement/ })).toHaveTextContent(
      'SumUp',
    );
    await user.type(within(dialog).getByRole('textbox', { name: /Montant du mouvement/ }), '230');
    await user.type(
      within(dialog).getByRole('textbox', { name: 'Commission du prestataire' }),
      '10',
    );
    const search = within(dialog).getByRole('textbox', { name: 'Rechercher un document' });
    await user.type(search, 'zzz');
    await waitFor(() =>
      expect(api.find('GET /v1/finance/invoices').at(-1)?.query.get('q')).toBe('zzz'),
    );
    expect(api.find('GET /v1/finance/invoices').at(-1)?.query.get('limit')).toBe('20');
    await user.clear(search);
    await waitFor(() =>
      expect(api.find('GET /v1/finance/invoices').at(-1)?.query.has('q')).toBe(false),
    );
    await pickNth(user, /^Document|Document$/, 0, /F-PARIS-2026-0001/);
    expect(within(dialog).getByRole('textbox', { name: 'Montant affecté' })).toHaveValue('120,00');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer un paiement' }));
    expect(within(dialog).getByText(/Le total affecté doit égaler/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Ajouter un document' }));
    await pickNth(user, /^Document|Document$/, 1, /F-2/);
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer un paiement' }));
    await waitFor(() => expect(api.find('POST /v1/finance/payments')).toHaveLength(1));
    expect(api.find('POST /v1/finance/payments')[0]?.body).toMatchObject({
      method: 'sumup',
      incoming: true,
      amount_cents: 23000,
      fees_cents: 1000,
      allocations: [
        { kind: 'invoice', id: 'I1', amount_cents: 12000 },
        { kind: 'invoice', id: 'I2', amount_cents: 12000 },
      ],
    });
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
  });

  it('records an outgoing manual payment for a purchase', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      ...candidates,
      'GET /v1/finance/payments': page([]),
      'POST /v1/finance/payments': () => problem(409, 'allocation_mismatch'),
    });
    renderWithRouter(<PaymentsPage />, {
      url: '/app/finance/payments?modal=payment-new',
      permissions: [Permissions.invoiceIssue, Permissions.invoiceRead],
    });
    const dialog = await screen.findByRole('dialog', { name: 'Enregistrer un paiement' });
    await user.click(
      within(dialog).getByRole('checkbox', { name: 'Encaissement (paiement reçu)' }),
    );
    expect(
      within(dialog).queryByRole('textbox', { name: 'Commission du prestataire' }),
    ).not.toBeInTheDocument();
    await chooseOption(user, 'Type de document', 'Achat');
    await pickNth(user, /^Document|Document$/, 0, /Filament PLA FA-9/);
    await user.type(within(dialog).getByRole('textbox', { name: /Montant du mouvement/ }), '120');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer un paiement' }));
    expect(await within(dialog).findByText(/ne peut pas recevoir ce paiement/)).toBeInTheDocument();
    expect(api.find('POST /v1/finance/payments')[0]?.body).toMatchObject({
      incoming: false,
      allocations: [{ kind: 'purchase', id: 'PU1' }],
    });
    await chooseOption(user, 'Type de document', 'Note de frais');
    await waitFor(() => expect(api.find('GET /v1/finance/expenses')).toHaveLength(1));
  });

  it('confirms or ignores bank transaction suggestions', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/payments': page([]),
      'GET /v1/finance/bank-transactions': page([
        matchTx(),
        matchTx({ id: 'T2', status: 'new', suggestions: [], remittance: undefined }),
      ]),
      'POST /v1/finance/bank-transactions/T1/confirm': payment(),
      'POST /v1/finance/bank-transactions/T2/ignore': noContent(),
    });
    renderWithRouter(<PaymentsPage />, {
      url: '/app/finance/payments',
      permissions: [Permissions.paymentConfirm, Permissions.paymentRead],
    });
    await user.click(await screen.findByRole('tab', { name: 'Rapprochement bancaire' }));
    expect(await screen.findByText('Confiance élevée (100)')).toBeInTheDocument();
    expect(screen.getByText('montant + numéro')).toBeInTheDocument();
    expect(api.find('GET /v1/finance/bank-transactions')[0]?.query.get('status')).toBe('suggested');
    await user.click(screen.getByRole('button', { name: 'Confirmer' }));
    const confirm = await screen.findByRole('dialog', { name: 'Confirmer le rapprochement' });
    await user.click(within(confirm).getByRole('button', { name: 'Confirmer' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/bank-transactions/T1/confirm')[0]?.body).toEqual({
        allocations: [{ kind: 'invoice', id: 'I1', amount_cents: 12000 }],
      }),
    );
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    await user.click(screen.getAllByRole('button', { name: 'Actions' })[1] as HTMLElement);
    await user.click(await screen.findByRole('menuitem', { name: 'Ignorer' }));
    const ignore = await screen.findByRole('dialog', { name: 'Ignorer cette transaction ?' });
    await user.click(within(ignore).getByRole('button', { name: 'Ignorer' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/bank-transactions/T2/ignore')).toHaveLength(1),
    );
    await chooseOption(user, 'Statut', 'Tous');
    await waitFor(() =>
      expect(
        api.find('GET /v1/finance/bank-transactions').some((c) => !c.query.has('status')),
      ).toBe(true),
    );
  });
});
