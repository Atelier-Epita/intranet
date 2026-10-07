import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { financeBase, invoice, party, quote } from '../../test/financeFixtures';
import { routerMock } from '../../test/routerMock';
import { QuoteDetailPage } from './QuoteDetailPage';
import { QuoteEditorPage } from './QuoteEditorPage';
import { QuotesPage } from './QuotesPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const Q = [
  Permissions.quoteRead,
  Permissions.quoteCreate,
  Permissions.quoteUpdate,
  Permissions.quoteDelete,
];

describe('QuotesPage', () => {
  it('lists quotes and filters by status', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/quotes': page([
        quote(),
        quote({ id: 'Q2', number: undefined, status: 'accepte' }),
      ]),
    });
    renderApp(<QuotesPage />, { permissions: Q });
    expect(await screen.findByRole('link', { name: 'D-PARIS-2026-0001' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: '(brouillon)' })).toBeInTheDocument();
    expect(screen.getAllByText('Accepté')).toHaveLength(2);
    await user.selectOptions(screen.getByLabelText('Statut'), 'envoye');
    await waitFor(() =>
      expect(api.calls.some((c) => c.query.get('status') === 'envoye')).toBe(true),
    );
  });
});

describe('QuoteEditorPage', () => {
  it('creates a draft quote with a customer and opens it', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/customers': page([party()]),
      'GET /v1/finance/customers/C1': party(),
      'POST /v1/finance/quotes': quote(),
    });
    renderApp(<QuoteEditorPage />, { permissions: Q });
    await user.click(screen.getByRole('button', { name: 'Enregistrer le brouillon' }));
    expect(screen.getAllByText('Ce champ est obligatoire.').length).toBeGreaterThan(0);
    await screen.findByRole('option', { name: 'Paris' });
    await user.selectOptions(screen.getByLabelText(/^Site/), 'paris');
    await user.type(screen.getByRole('combobox', { name: 'Client' }), 'EP');
    await user.click(await screen.findByRole('option', { name: /EPITA/ }));
    await user.type(screen.getByLabelText('Désignation, ligne 1'), 'Formation');
    await user.type(screen.getByLabelText('Prix unitaire HT, ligne 1'), '250');
    await user.click(screen.getByRole('button', { name: 'Enregistrer le brouillon' }));
    await waitFor(() => expect(routerMock.navigate).toHaveBeenCalled());
    expect(api.find('POST /v1/finance/quotes')[0]?.body).toMatchObject({
      site_id: 'paris',
      customer_id: 'C1',
      lines: [
        { description: 'Formation', quantity: 1000, unit_price_cents: 25000, vat_rate_bp: 2000 },
      ],
    });
  });
});

describe('QuoteDetailPage', () => {
  it('edits a draft, sends it and deletes drafts', async () => {
    const user = userEvent.setup();
    const createObjectURL = vi.fn(() => 'blob:x');
    vi.stubGlobal('URL', Object.assign(URL, { createObjectURL, revokeObjectURL: vi.fn() }));
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/customers/C1': party(),
      'GET /v1/finance/quotes/Q1': quote(),
      'PATCH /v1/finance/quotes/Q1': quote({ version: 2, subject: 'Nouveau' }),
      'POST /v1/finance/quotes/Q1/status': quote({ version: 3, status: 'envoye' }),
      'GET /v1/finance/quotes/Q1/pdf': () => new Response('pdf'),
      'DELETE /v1/finance/quotes/Q1': noContent(),
    });
    renderApp(<QuoteDetailPage id="Q1" />, { permissions: Q });
    expect(
      await screen.findByRole('heading', { name: 'Devis D-PARIS-2026-0001' }),
    ).toBeInTheDocument();
    expect(await screen.findByRole('link', { name: 'EPITA' })).toBeInTheDocument();
    await user.clear(screen.getByLabelText('Objet'));
    await user.type(screen.getByLabelText('Objet'), 'Nouveau');
    await user.click(screen.getByRole('button', { name: 'Enregistrer le brouillon' }));
    await waitFor(() =>
      expect(api.find('PATCH /v1/finance/quotes/Q1')[0]?.body).toMatchObject({
        subject: 'Nouveau',
        site_id: 'paris',
      }),
    );
    await user.click(screen.getByRole('button', { name: 'Télécharger le PDF' }));
    await waitFor(() => expect(createObjectURL).toHaveBeenCalled());
    await user.click(await screen.findByRole('button', { name: 'Marquer comme envoyé' }));
    expect(await screen.findByText('Envoyé')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Marquer comme accepté' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Supprimer' })).not.toBeInTheDocument();
  });

  it('converts an accepted quote and reports conflicts', async () => {
    const user = userEvent.setup();
    let fail = true;
    mockApi({
      ...financeBase,
      'GET /v1/finance/quotes/Q1': quote({ status: 'accepte', customer_id: undefined }),
      'POST /v1/finance/quotes/Q1/convert': () =>
        fail
          ? problem(409, 'quote_converted')
          : { quote: quote({ status: 'accepte', invoice_id: 'I1' }), invoice: invoice() },
    });
    renderApp(<QuoteDetailPage id="Q1" />, { permissions: [...Q, Permissions.invoiceCreate] });
    await user.click(await screen.findByRole('button', { name: 'Convertir en facture' }));
    expect(screen.getByText('Non renseigné')).toBeInTheDocument();
    expect(await screen.findByText('Ce devis a déjà été converti en facture.')).toBeInTheDocument();
    fail = false;
    await user.click(screen.getByRole('button', { name: 'Convertir en facture' }));
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({
        to: '/app/finances/factures/$invoiceId',
        params: { invoiceId: 'I1' },
      }),
    );
  });

  it('deletes a draft quote', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/quotes/Q1': quote({ customer_id: undefined }),
      'DELETE /v1/finance/quotes/Q1': noContent(),
    });
    renderApp(<QuoteDetailPage id="Q1" />, { permissions: Q });
    await user.click(await screen.findByRole('button', { name: 'Supprimer' }));
    await user.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/finance/quotes/Q1')).toHaveLength(1));
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({ to: '/app/finances/devis' }),
    );
  });

  it('is read-only for readers', async () => {
    mockApi({ ...financeBase, 'GET /v1/finance/quotes/Q1': quote({ customer_id: undefined }) });
    renderApp(<QuoteDetailPage id="Q1" />, { permissions: [Permissions.quoteRead] });
    expect(await screen.findByText('Découpe laser')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Marquer comme envoyé' })).not.toBeInTheDocument();
    expect(screen.getByRole('region', { name: 'Totaux enregistrés' })).toBeInTheDocument();
  });
});
