import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { financeBase, invoice, issued, payment } from '../../test/financeFixtures';
import { routerMock } from '../../test/routerMock';
import { InvoiceDetailPage } from './InvoiceDetailPage';
import { InvoiceEditorPage } from './InvoiceEditorPage';
import { InvoicesPage } from './InvoicesPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const I = [
  Permissions.invoiceRead,
  Permissions.invoiceCreate,
  Permissions.invoiceUpdate,
  Permissions.invoiceDelete,
  Permissions.invoiceIssue,
];

describe('InvoicesPage', () => {
  it('lists invoices, filters kind and overdue ones', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': (c: { query: URLSearchParams }) =>
        page(
          c.query.get('overdue') === 'true'
            ? [issued({ due_date: '2020-01-01' })]
            : [
                issued({ due_date: '2020-01-01' }),
                issued({ id: 'I2', number: 'F-PARIS-2026-0002', due_date: '2999-01-01' }),
                invoice({ id: 'A1', kind: 'credit_note', number: 'A-PARIS-2026-0001' }),
              ],
        ),
    });
    renderApp(<InvoicesPage />, { permissions: I });
    expect(await screen.findByRole('link', { name: 'F-PARIS-2026-0002' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Nouvelle facture' })).toBeInTheDocument();
    await user.click(screen.getByLabelText('En retard uniquement'));
    await waitFor(() =>
      expect(screen.queryByRole('link', { name: 'F-PARIS-2026-0002' })).not.toBeInTheDocument(),
    );
    expect(screen.getByRole('link', { name: 'F-PARIS-2026-0001' })).toBeInTheDocument();
    await user.selectOptions(screen.getByLabelText('Type'), 'credit_note');
    await waitFor(() =>
      expect(api.calls.some((c) => c.query.get('kind') === 'credit_note')).toBe(true),
    );
    await user.type(screen.getByLabelText('Rechercher'), 'acme');
    await waitFor(() =>
      expect(
        api
          .find('GET /v1/finance/invoices')
          .some((c) => c.query.get('q') === 'acme' && c.query.get('overdue') === 'true'),
      ).toBe(true),
    );
    await user.clear(screen.getByLabelText('Rechercher'));
    await waitFor(() =>
      expect(api.find('GET /v1/finance/invoices').at(-1)?.query.has('q')).toBe(false),
    );
  });
});

describe('InvoiceEditorPage', () => {
  it('requires an exemption reason with a 0 % line', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...financeBase, 'POST /v1/finance/invoices': invoice() });
    renderApp(<InvoiceEditorPage />, { permissions: I });
    await screen.findByRole('option', { name: 'Paris' });
    await user.selectOptions(screen.getByLabelText(/^Site/), 'paris');
    await user.type(screen.getByLabelText('Désignation, ligne 1'), 'Don');
    await user.type(screen.getByLabelText('Prix unitaire HT, ligne 1'), '10');
    await user.selectOptions(screen.getByLabelText('TVA, ligne 1'), '0');
    await user.click(screen.getByRole('button', { name: 'Enregistrer le brouillon' }));
    expect(screen.getByLabelText(/Motif d'exonération/)).toHaveAttribute('aria-invalid', 'true');
    await user.type(screen.getByLabelText(/Motif d'exonération/), 'Art. 261-7 CGI');
    await user.click(screen.getByRole('button', { name: 'Enregistrer le brouillon' }));
    await waitFor(() => expect(routerMock.navigate).toHaveBeenCalled());
    expect(api.find('POST /v1/finance/invoices')[0]?.body).toMatchObject({
      vat_exemption_reason: 'Art. 261-7 CGI',
      operation_category: 'services',
    });
  });
});

describe('InvoiceDetailPage', () => {
  it('issues a draft after the immutability warning and offers step-up', async () => {
    const user = userEvent.setup();
    let stepUp = true;
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/customers/C1': problem(404, 'not_found'),
      'GET /v1/finance/invoices/I1': invoice(),
      'PATCH /v1/finance/invoices/I1': invoice({ version: 2 }),
      'POST /v1/finance/invoices/I1/issue': () =>
        stepUp ? problem(403, 'step_up_required') : issued({ version: 3 }),
      'GET /v1/finance/payments': page([]),
    });
    renderApp(<InvoiceDetailPage id="I1" />, { permissions: I });
    expect(await screen.findByRole('heading', { name: 'Facture (brouillon)' })).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Enregistrer le brouillon' }));
    await waitFor(() => expect(api.find('PATCH /v1/finance/invoices/I1')).toHaveLength(1));
    await user.click(await screen.findByRole('button', { name: 'Émettre la facture' }));
    expect(screen.getByText(/attribue définitivement le prochain numéro/)).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Confirmer : Émettre la facture' }));
    expect(await screen.findByRole('link', { name: /clé d'accès/ })).toBeInTheDocument();
    stepUp = false;
    await user.click(screen.getByRole('button', { name: 'Émettre la facture' }));
    await user.click(await screen.findByRole('button', { name: 'Confirmer : Émettre la facture' }));
    expect(
      await screen.findByRole('heading', { name: 'Facture F-PARIS-2026-0001' }),
    ).toBeInTheDocument();
    expect(screen.getByText(/ne peut plus être modifié/)).toBeInTheDocument();
  });

  it('deletes a draft credit note', async () => {
    const user = userEvent.setup();
    mockApi({
      ...financeBase,
      'GET /v1/finance/invoices/A1': invoice({
        id: 'A1',
        kind: 'credit_note',
        credited_invoice_id: 'I1',
        credited_number: 'F-1',
        customer_id: undefined,
      }),
      'DELETE /v1/finance/invoices/A1': noContent(),
    });
    renderApp(<InvoiceDetailPage id="A1" />, {
      permissions: [Permissions.invoiceRead, Permissions.invoiceDelete],
    });
    expect(
      await screen.findByRole('link', { name: 'Avoir de la facture F-1' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: "Émettre l'avoir" })).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Supprimer' }));
    await user.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({ to: '/app/finance/invoices' }),
    );
  });

  it('shows an issued invoice with files, archiving, payments and credit notes', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/customers/C1': problem(404, 'not_found'),
      'GET /v1/finance/invoices/I1': issued({
        pdf: { state: 'pending', attempts: 2 },
        quote_id: 'Q1',
        paid_cents: 2000,
      }),
      'POST /v1/finance/invoices/I1/archive': issued({ version: 2 }),
      'GET /v1/finance/payments': page([
        payment({ amount_cents: 2000, fees_cents: 50, reference: 'VIR' }),
      ]),
      'POST /v1/finance/payments': payment(),
      'POST /v1/finance/invoices/I1/credit-notes': invoice({ id: 'A1', kind: 'credit_note' }),
      'GET /v1/finance/invoices': page([]),
    });
    renderApp(<InvoiceDetailPage id="I1" />, { permissions: [...I, Permissions.paymentRecord] });
    expect(
      await screen.findByText(/archivage du PDF est en attente \(tentatives : 2\)/),
    ).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Issue du devis' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Télécharger le XML Factur-X' })).toBeInTheDocument();
    expect(await screen.findByText('VIR')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: "Relancer l'archivage" }));
    await waitFor(() => expect(api.find('POST /v1/finance/invoices/I1/archive')).toHaveLength(1));

    await user.click(screen.getByRole('button', { name: 'Enregistrer un paiement' }));
    // The archive response (nothing paid yet) replaced the invoice.
    expect(screen.getByLabelText(/Montant du mouvement/)).toHaveValue('120,00');
    await user.click(
      screen.getAllByRole('button', { name: 'Enregistrer un paiement' })[0] as HTMLElement,
    );
    await waitFor(() => expect(api.find('POST /v1/finance/payments')).toHaveLength(1));
    expect(api.find('POST /v1/finance/payments')[0]?.body).toMatchObject({
      incoming: true,
      amount_cents: 12000,
      allocations: [{ kind: 'invoice', id: 'I1', amount_cents: 12000 }],
    });

    await user.click(screen.getByRole('button', { name: 'Créer un avoir' }));
    await user.type(screen.getByLabelText("Motif de l'avoir"), 'Erreur de prix');
    await user.click(
      screen.getAllByRole('button', { name: 'Créer un avoir' }).at(-1) as HTMLElement,
    );
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({
        to: '/app/finance/invoices/$invoiceId',
        params: { invoiceId: 'A1' },
      }),
    );
    expect(api.find('POST /v1/finance/invoices/I1/credit-notes')[0]?.body).toEqual({
      reason: 'Erreur de prix',
    });
  });

  it('drafts a partial credit note from lines', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/invoices/I1': issued({ customer_id: undefined }),
      'POST /v1/finance/invoices/I1/credit-notes': invoice({ id: 'A2', kind: 'credit_note' }),
    });
    renderApp(<InvoiceDetailPage id="I1" />, {
      permissions: [Permissions.invoiceRead, Permissions.invoiceCreate],
    });
    await user.click(await screen.findByRole('button', { name: 'Créer un avoir' }));
    await user.click(screen.getByLabelText('Avoir partiel (lignes à créditer)'));
    await user.click(
      screen.getAllByRole('button', { name: 'Créer un avoir' }).at(-1) as HTMLElement,
    );
    expect(api.find('POST /v1/finance/invoices/I1/credit-notes')).toHaveLength(0);
    await user.type(screen.getByLabelText('Désignation, ligne 1'), 'Remise');
    await user.type(screen.getByLabelText('Prix unitaire HT, ligne 1'), '5');
    await user.click(
      screen.getAllByRole('button', { name: 'Créer un avoir' }).at(-1) as HTMLElement,
    );
    await waitFor(() =>
      expect(api.find('POST /v1/finance/invoices/I1/credit-notes')[0]?.body).toMatchObject({
        lines: [{ description: 'Remise', unit_price_cents: 500 }],
      }),
    );
  });
});
