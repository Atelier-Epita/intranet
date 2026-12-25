import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { financeBase, invoice, issued, line, payment } from '../../test/financeFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { chooseOption } from '../../test/ui';
import { InvoicesPage } from './InvoicesPage';

const I = [
  Permissions.invoiceRead,
  Permissions.invoiceCreate,
  Permissions.invoiceUpdate,
  Permissions.invoiceDelete,
  Permissions.invoiceIssue,
];

function render(url = '/app/finance/invoices', permissions: string[] = I) {
  return renderWithRouter(<InvoicesPage />, { url, permissions });
}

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
    render();
    expect(await screen.findByRole('rowheader', { name: 'F-PARIS-2026-0002' })).toBeInTheDocument();
    expect(screen.getAllByText('En retard').length).toBeGreaterThan(0);
    expect(screen.getByRole('button', { name: 'Nouvelle facture' })).toBeInTheDocument();
    await user.click(screen.getByRole('switch', { name: 'En retard uniquement' }));
    await waitFor(() =>
      expect(
        screen.queryByRole('rowheader', { name: 'F-PARIS-2026-0002' }),
      ).not.toBeInTheDocument(),
    );
    await chooseOption(user, 'Type', 'Avoir');
    await waitFor(() =>
      expect(api.calls.some((c) => c.query.get('kind') === 'credit_note')).toBe(true),
    );
    const search = screen.getByRole('searchbox', { name: 'Rechercher' });
    await user.type(search, 'acme');
    await waitFor(() =>
      expect(
        api
          .find('GET /v1/finance/invoices')
          .some((c) => c.query.get('q') === 'acme' && c.query.get('overdue') === 'true'),
      ).toBe(true),
    );
    await user.clear(search);
    await waitFor(() =>
      expect(api.find('GET /v1/finance/invoices').at(-1)?.query.has('q')).toBe(false),
    );
    await user.click(screen.getByRole('button', { name: /initialiser/ }));
  });

  it('shows the latest invoices first and sorts by the clicked column', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...financeBase, 'GET /v1/finance/invoices': page([issued()], 'c1') });
    const { router } = render();
    await screen.findByRole('rowheader', { name: 'F-PARIS-2026-0001' });
    const last = () => api.find('GET /v1/finance/invoices').at(-1)?.query;
    const header = (name: string) => screen.getByRole('columnheader', { name });
    expect(last()?.get('sort')).toBe('-date');
    expect(header('Date')).toHaveAttribute('aria-sort', 'descending');
    await user.click(screen.getByRole('button', { name: /Page suivante/ }));
    await waitFor(() => expect(last()?.get('cursor')).toBe('c1'));

    await user.click(header('Date'));
    await waitFor(() => expect(last()?.get('sort')).toBe('date'));
    expect(last()?.has('cursor')).toBe(false);
    expect(header('Date')).toHaveAttribute('aria-sort', 'ascending');
    expect(currentSearch(router)).toBe('?sort=date');
    await user.click(header('Date'));
    await waitFor(() => expect(currentSearch(router)).toBe(''));
    await user.click(header('Total TTC'));
    await waitFor(() => expect(last()?.get('sort')).toBe('total'));
    expect(header('Reste à payer')).not.toHaveAttribute('aria-sort');
  });

  it('opens a shared link with its filters, order and document, and shares it again', async () => {
    const user = userEvent.setup();
    const url =
      '/app/finance/invoices?q=acme&status=issued&site=paris&overdue=true&sort=total&panel=invoice&id=I1';
    window.history.replaceState(null, '', url);
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': page([issued()]),
      'GET /v1/finance/invoices/I1': issued(),
      'GET /v1/finance/payments': page([]),
      'POST /v1/shortlinks': { id: 'x', path: url, url: 'https://intra.test/s/x' },
    });
    render(url);
    const dialog = await screen.findByRole('dialog');
    expect(Object.fromEntries(api.find('GET /v1/finance/invoices')[0]?.query ?? [])).toEqual({
      q: 'acme',
      status: 'issued',
      site: 'paris',
      overdue: 'true',
      sort: 'total',
      limit: '25',
    });
    await user.click(within(dialog).getByRole('button', { name: 'Partager cette fiche' }));
    await waitFor(() => expect(api.find('POST /v1/shortlinks')[0]?.body).toEqual({ path: url }));
    window.history.replaceState(null, '', '/');
  });

  it('flags invoices settled by unconfirmed bank matches and keeps them out of the overdue ones', async () => {
    const gross = issued().totals?.gross_cents ?? 0;
    mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': page([
        issued({ due_date: '2020-01-01', provisional_paid_cents: gross }),
        issued({
          id: 'I2',
          number: 'F-PARIS-2026-0002',
          due_date: '2999-01-01',
          provisional_paid_cents: 1000,
        }),
        issued({ id: 'I3', number: 'F-PARIS-2026-0003', due_date: '2999-01-01' }),
      ]),
    });
    render();
    expect(await screen.findByText('Payée (à confirmer)')).toBeInTheDocument();
    expect(screen.getByText('Partiellement payée (à confirmer)')).toBeInTheDocument();
    const plain = (await screen.findByRole('rowheader', { name: 'F-PARIS-2026-0003' })).closest(
      'tr',
    );
    expect(within(plain as HTMLElement).getByText('Émise')).toBeInTheDocument();
    expect(screen.queryByText('En retard')).not.toBeInTheDocument();
  });

  it('requires an exemption reason with a 0 % line', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': page([]),
      'POST /v1/finance/invoices': invoice(),
      'GET /v1/finance/invoices/I1': invoice({ customer_id: undefined }),
    });
    render('/app/finance/invoices?modal=invoice-edit&doc=new');
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle facture' });
    await chooseOption(user, /Choisir/, 'Paris');
    await user.type(within(dialog).getByLabelText('Désignation, ligne 1'), 'Don');
    await user.type(within(dialog).getByLabelText('Prix unitaire HT, ligne 1'), '10');
    await user.selectOptions(within(dialog).getByLabelText('TVA, ligne 1'), '0');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer le brouillon' }));
    const reason = within(dialog).getByRole('textbox', { name: /Motif d'exonération/ });
    expect(reason).toHaveAttribute('aria-invalid', 'true');
    await user.type(reason, 'Art. 261-7 CGI');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer le brouillon' }));
    await waitFor(() => expect(api.find('POST /v1/finance/invoices')).toHaveLength(1));
    expect(api.find('POST /v1/finance/invoices')[0]?.body).toMatchObject({
      vat_exemption_reason: 'Art. 261-7 CGI',
      operation_category: 'services',
    });
  });

  it('issues a draft after the immutability warning and offers step-up', async () => {
    const user = userEvent.setup();
    let stepUp = true;
    let current = invoice();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': page([]),
      'GET /v1/finance/customers/C1': problem(404, 'not_found'),
      'GET /v1/finance/invoices/I1': () => current,
      'GET /v1/finance/invoices/I1/checks': {
        regime: 'b2b',
        platform: true,
        checks: [{ code: 'buyer_siren', severity: 'warning' }],
      },
      'POST /v1/finance/invoices/I1/issue': () => {
        if (stepUp) return problem(403, 'step_up_required');
        current = issued({ version: 3 });
        return current;
      },
      'GET /v1/finance/payments': page([]),
      'POST /v1/auth/step-up/challenge': { methods: ['totp'] },
    });
    render('/app/finance/invoices?panel=invoice&id=I1');
    expect(await screen.findByRole('dialog', { name: 'Facture (brouillon)' })).toBeInTheDocument();
    await user.click(await screen.findByRole('button', { name: 'Émettre la facture' }));
    const confirm = await screen.findByRole('dialog', { name: 'Émettre la facture' });
    expect(
      within(confirm).getByText(/attribue définitivement le prochain numéro/),
    ).toBeInTheDocument();
    expect(await within(confirm).findByText(/SIREN ou SIRET du client manquant/)).toBeVisible();
    expect(within(confirm).getByText(/transmise automatiquement/)).toBeVisible();
    await user.click(within(confirm).getByRole('button', { name: 'Émettre la facture' }));
    const stepUpDialog = await screen.findByRole('dialog', { name: 'Valider votre identité' });
    await user.click(within(stepUpDialog).getByRole('button', { name: 'Annuler' }));
    expect(
      await within(confirm).findByRole('button', { name: 'Valider mon identité' }),
    ).toBeInTheDocument();
    stepUp = false;
    await user.click(within(confirm).getByRole('button', { name: 'Émettre la facture' }));
    expect(
      await screen.findByRole('dialog', { name: 'Facture F-PARIS-2026-0001' }),
    ).toBeInTheDocument();
    expect(screen.getByText(/ne peut plus être modifié/)).toBeInTheDocument();
    const sent = api.find('POST /v1/finance/invoices/I1/issue');
    expect(sent.map((c) => c.body)).toEqual([
      { version: invoice().version },
      { version: invoice().version },
    ]);
  });

  it('does not issue an invoice that lacks mandatory information', async () => {
    mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': page([]),
      'GET /v1/finance/customers/C1': problem(404, 'not_found'),
      'GET /v1/finance/invoices/I1': invoice(),
      'GET /v1/finance/invoices/I1/checks': {
        platform: false,
        checks: [
          { code: 'seller_siret', severity: 'error' },
          { code: 'brand_new', severity: 'warning' },
        ],
      },
    });
    render('/app/finance/invoices?panel=invoice&id=I1&modal=invoice-issue');
    const confirm = await screen.findByRole('dialog', { name: 'Émettre la facture' });
    expect(await within(confirm).findByText("SIRET de l'organisation manquant.")).toBeVisible();
    expect(within(confirm).getByText('brand_new')).toBeVisible();
    expect(within(confirm).getByRole('button', { name: 'Émettre la facture' })).toBeDisabled();
  });

  it('follows the transmission and sends a rejected invoice again', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': page([]),
      'GET /v1/finance/payments': page([]),
      'GET /v1/finance/customers/C1': problem(404, 'not_found'),
      'GET /v1/finance/invoices/I1': issued({
        regime: 'b2b',
        transmission: {
          state: 'rejected',
          reasons: [{ code: 'DEST_ERR', message: 'Unknown SIREN' }],
          events: [{ code: '213', at: '2026-10-07T10:00:00Z', reason: 'DEST_ERR' }],
        },
        capabilities: { transmit: true },
      }),
      'POST /v1/finance/invoices/I1/transmit': issued({
        regime: 'b2b',
        transmission: { state: 'pending' },
        capabilities: {},
      }),
    });
    render('/app/finance/invoices?panel=invoice&id=I1');
    const section = await screen.findByRole('region', { name: 'Facturation électronique' });
    expect(within(section).getByText('Erreur de destinataire · Unknown SIREN')).toBeVisible();
    await user.click(within(section).getByRole('button', { name: 'Transmettre' }));
    const dialog = await screen.findByRole('dialog', { name: 'Transmettre' });
    await user.click(within(dialog).getByRole('button', { name: 'Transmettre' }));
    await waitFor(() => expect(api.find('POST /v1/finance/invoices/I1/transmit')).toHaveLength(1));
    expect(await within(section).findByText('En attente de transmission')).toBeVisible();
    expect(within(section).queryByRole('button', { name: 'Transmettre' })).toBeNull();
  });

  it('deletes a draft credit note', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': page([]),
      'GET /v1/finance/invoices/A1': invoice({
        id: 'A1',
        kind: 'credit_note',
        credited_invoice_id: 'I1',
        credited_number: 'F-1',
        customer_id: undefined,
      }),
      'DELETE /v1/finance/invoices/A1': noContent(),
    });
    const { router } = render('/app/finance/invoices?panel=invoice&id=A1', [
      Permissions.invoiceRead,
      Permissions.invoiceDelete,
    ]);
    expect(
      await screen.findByRole('link', { name: 'Avoir de la facture F-1' }),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: "Émettre l'avoir" })).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: 'Supprimer ce brouillon ?' });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/finance/invoices/A1')).toHaveLength(1));
    await waitFor(() => expect(currentSearch(router)).not.toContain('panel'));
  });

  it('shows an issued invoice with files, archiving, payments and credit notes', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': page([]),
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
      'GET /v1/finance/invoices/A1': invoice({ id: 'A1', kind: 'credit_note' }),
    });
    const { router } = render('/app/finance/invoices?panel=invoice&id=I1', [
      ...I,
      Permissions.paymentRecord,
    ]);
    expect(
      await screen.findByText(/archivage du PDF est en attente \(tentatives : 2\)/),
    ).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Issue du devis' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Télécharger le XML Factur-X' })).toBeInTheDocument();
    expect(screen.getByText('Pénalités de retard : 3 fois le taux légal.')).toBeInTheDocument();
    expect(await screen.findByText('VIR')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: "Relancer l'archivage" }));
    await waitFor(() => expect(api.find('POST /v1/finance/invoices/I1/archive')).toHaveLength(1));

    await user.click(screen.getByRole('button', { name: 'Enregistrer un paiement' }));
    const pay = await screen.findByRole('dialog', { name: 'Enregistrer un paiement' });
    // The archive response (nothing paid yet) replaced the invoice.
    expect(within(pay).getByRole('textbox', { name: /Montant du mouvement/ })).toHaveValue(
      '120,00',
    );
    await user.click(within(pay).getByRole('button', { name: 'Enregistrer un paiement' }));
    await waitFor(() => expect(api.find('POST /v1/finance/payments')).toHaveLength(1));
    expect(api.find('POST /v1/finance/payments')[0]?.body).toMatchObject({
      incoming: true,
      amount_cents: 12000,
      allocations: [{ kind: 'invoice', id: 'I1', amount_cents: 12000 }],
    });
    await waitFor(() =>
      expect(
        screen.queryByRole('dialog', { name: 'Enregistrer un paiement' }),
      ).not.toBeInTheDocument(),
    );

    await user.click(screen.getByRole('button', { name: 'Créer un avoir' }));
    const credit = await screen.findByRole('dialog', { name: 'Créer un avoir' });
    await user.type(within(credit).getByRole('textbox', { name: "Motif de l'avoir" }), 'Erreur');
    await user.click(within(credit).getByRole('button', { name: 'Créer un avoir' }));
    await waitFor(() => expect(currentSearch(router)).toContain('id=A1'));
    expect(api.find('POST /v1/finance/invoices/I1/credit-notes')[0]?.body).toEqual({
      reason: 'Erreur',
    });
  });

  it('drafts a partial credit note from lines', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': page([]),
      'GET /v1/finance/invoices/I1': issued({
        customer_id: undefined,
        lines: [
          { ...line, id: 'L1' },
          { ...line, id: 'L2', parent_id: 'L1', description: 'Gravure' },
        ],
      }),
      'POST /v1/finance/invoices/I1/credit-notes': invoice({ id: 'A2', kind: 'credit_note' }),
      'GET /v1/finance/invoices/A2': invoice({ id: 'A2', kind: 'credit_note' }),
    });
    render('/app/finance/invoices?panel=invoice&id=I1&modal=credit-note', [
      Permissions.invoiceRead,
      Permissions.invoiceCreate,
    ]);
    const credit = await screen.findByRole('dialog', { name: 'Créer un avoir' });
    await user.click(within(credit).getByLabelText('Avoir partiel (lignes à créditer)'));
    // The option stays once its article is gone, on its own.
    await user.click(within(credit).getByRole('button', { name: 'Retirer la ligne 1' }));
    const price = within(credit).getByLabelText('Prix unitaire HT, ligne 1');
    await user.clear(price);
    await user.click(within(credit).getByRole('button', { name: 'Créer un avoir' }));
    expect(api.find('POST /v1/finance/invoices/I1/credit-notes')).toHaveLength(0);
    await user.type(price, '5');
    await user.click(within(credit).getByRole('button', { name: 'Créer un avoir' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/invoices/I1/credit-notes')[0]?.body).toMatchObject({
        lines: [{ id: 'L2', description: 'Gravure', unit_price_cents: 500 }],
      }),
    );
    const sent = api.find('POST /v1/finance/invoices/I1/credit-notes')[0]?.body;
    expect((sent as { lines: object[] }).lines[0]).not.toHaveProperty('parent_id');
  });
});
