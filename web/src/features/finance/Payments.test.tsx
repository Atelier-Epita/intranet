import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import {
  expense,
  financeBase,
  issued,
  matchTx,
  payment,
  purchase,
} from '../../test/financeFixtures';
import { PaymentsPage } from './PaymentsPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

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

describe('PaymentsPage', () => {
  it('shows the history of the first site for readers only', async () => {
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/payments': page([payment({ reference: 'VIR-1' })]),
    });
    renderApp(<PaymentsPage />, { permissions: [Permissions.paymentRead] });
    expect(await screen.findByText('VIR-1')).toBeInTheDocument();
    expect(api.find('GET /v1/finance/payments')[0]?.query.get('site')).toBe('paris');
    expect(screen.getByText('Virement')).toBeInTheDocument();
    expect(screen.queryByRole('tab', { name: 'Saisie manuelle' })).not.toBeInTheDocument();
    expect(screen.queryByRole('tab', { name: 'Rapprochement bancaire' })).not.toBeInTheDocument();
  });

  it('records a grouped SumUp payout that must balance with the fees', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      ...candidates,
      'GET /v1/finance/payments': page([]),
      'POST /v1/finance/payments': payment(),
    });
    renderApp(<PaymentsPage />, {
      permissions: [Permissions.paymentRecord, Permissions.paymentRead],
    });
    await user.click(await screen.findByRole('tab', { name: 'Versements SumUp' }));
    expect(screen.getByLabelText('Moyen de paiement')).toHaveValue('sumup');
    await user.type(screen.getByLabelText(/Montant du mouvement/), '230');
    await user.type(screen.getByLabelText('Commission du prestataire'), '10');
    await screen.findByRole('option', { name: /F-PARIS-2026-0001/ });
    await user.type(screen.getByLabelText('Rechercher un document'), 'zzz');
    await waitFor(() =>
      expect(screen.queryByRole('option', { name: /F-PARIS-2026-0001/ })).not.toBeInTheDocument(),
    );
    expect(api.find('GET /v1/finance/invoices').at(-1)?.query.get('limit')).toBe('20');
    await user.clear(screen.getByLabelText('Rechercher un document'));
    await screen.findByRole('option', { name: /F-PARIS-2026-0001/ });
    await user.selectOptions(screen.getByLabelText('Document'), 'I1');
    expect(screen.getByLabelText('Montant affecté')).toHaveValue('120,00');
    await user.click(screen.getByRole('button', { name: 'Enregistrer un paiement' }));
    expect(screen.getByText(/Le total affecté doit égaler/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Ajouter un document' }));
    const docs = screen.getAllByLabelText('Document');
    await user.selectOptions(docs[1] as HTMLElement, 'I2');
    await user.click(screen.getByRole('button', { name: 'Enregistrer un paiement' }));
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
    expect(await screen.findByText('Paiement enregistré.')).toBeInTheDocument();
  });

  it('records an outgoing manual payment for a purchase', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      ...candidates,
      'GET /v1/finance/payments': page([]),
      'POST /v1/finance/payments': () => problem(409, 'allocation_mismatch'),
    });
    renderApp(<PaymentsPage />, {
      permissions: [Permissions.invoiceIssue, Permissions.invoiceRead],
    });
    await user.click(await screen.findByRole('tab', { name: 'Saisie manuelle' }));
    await user.click(screen.getByLabelText('Encaissement (paiement reçu)'));
    expect(screen.queryByLabelText('Commission du prestataire')).not.toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText('Type de document'), 'purchase');
    await screen.findByRole('option', { name: /Filament PLA FA-9/ });
    await user.selectOptions(screen.getByLabelText('Document'), 'PU1');
    await user.type(screen.getByLabelText(/Montant du mouvement/), '120');
    await user.click(screen.getByRole('button', { name: 'Enregistrer un paiement' }));
    expect(await screen.findByText(/ne peut pas recevoir ce paiement/)).toBeInTheDocument();
    expect(api.find('POST /v1/finance/payments')[0]?.body).toMatchObject({
      incoming: false,
      allocations: [{ kind: 'purchase', id: 'PU1' }],
    });
    await user.selectOptions(screen.getByLabelText('Type de document'), 'expense');
    expect(await screen.findByRole('option', { name: /Train Lyon/ })).toBeInTheDocument();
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
    renderApp(<PaymentsPage />, {
      permissions: [Permissions.paymentConfirm, Permissions.paymentRead],
    });
    await user.click(await screen.findByRole('tab', { name: 'Rapprochement bancaire' }));
    expect(await screen.findByText('Confiance élevée (100)')).toBeInTheDocument();
    expect(screen.getByText('montant + numéro')).toBeInTheDocument();
    expect(api.find('GET /v1/finance/bank-transactions')[0]?.query.get('status')).toBe('suggested');
    await user.click(screen.getByRole('button', { name: 'Confirmer' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/bank-transactions/T1/confirm')[0]?.body).toEqual({
        allocations: [{ kind: 'invoice', id: 'I1', amount_cents: 12000 }],
      }),
    );
    await user.click(screen.getAllByRole('button', { name: 'Ignorer' })[1] as HTMLElement);
    await waitFor(() =>
      expect(api.find('POST /v1/finance/bank-transactions/T2/ignore')).toHaveLength(1),
    );
    await user.selectOptions(screen.getByLabelText('Statut'), '');
    await waitFor(() =>
      expect(
        api.find('GET /v1/finance/bank-transactions').some((c) => !c.query.has('status')),
      ).toBe(true),
    );
  });
});
