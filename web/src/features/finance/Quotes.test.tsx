import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { financeBase, invoice, party, quote, TREASURER } from '../../test/financeFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { chooseOption, pickAsync } from '../../test/ui';
import { QuotesPage } from './QuotesPage';

const Q = [
  Permissions.quoteRead,
  Permissions.quoteCreate,
  Permissions.quoteUpdate,
  Permissions.quoteDelete,
];

function render(url = '/app/finance/quotes', permissions: string[] = Q) {
  return renderWithRouter(<QuotesPage />, { url, permissions });
}

describe('QuotesPage', () => {
  it('lists quotes, filters by status and opens the details', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/quotes': page([
        quote(),
        quote({ id: 'Q2', number: undefined, status: 'signed' }),
      ]),
      'GET /v1/finance/quotes/Q1': quote({ customer_id: undefined }),
    });
    const { router } = render();
    expect(await screen.findByRole('rowheader', { name: 'D-PARIS-2026-0001' })).toBeInTheDocument();
    expect(screen.getByRole('rowheader', { name: '(brouillon)' })).toBeInTheDocument();
    await chooseOption(user, 'Statut', 'Envoyé');
    await waitFor(() => expect(api.calls.some((c) => c.query.get('status') === 'sent')).toBe(true));
    await user.click(screen.getByRole('rowheader', { name: 'D-PARIS-2026-0001' }));
    expect(currentSearch(router)).toContain('panel=quote');
    expect(await screen.findByRole('dialog', { name: /Devis D-PARIS/ })).toBeInTheDocument();
  });

  it('creates a draft quote with a customer and opens it', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/quotes': page([]),
      'GET /v1/finance/customers': page([party()]),
      'GET /v1/finance/customers/C1': party(),
      'POST /v1/finance/quotes': quote(),
      'GET /v1/finance/quotes/Q1': quote(),
    });
    const { router } = render();
    await user.click(await screen.findByRole('button', { name: 'Nouveau devis' }));
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau devis' });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer le brouillon' }));
    expect(within(dialog).getAllByText('Ce champ est obligatoire.').length).toBeGreaterThan(0);
    await chooseOption(user, /Choisir/, 'Paris');
    await pickAsync(user, 'Client', 'EP', /EPITA/, dialog);
    await user.type(within(dialog).getByLabelText('Désignation, ligne 1'), 'Formation');
    await user.type(within(dialog).getByLabelText('Prix unitaire HT, ligne 1'), '250');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer le brouillon' }));
    await waitFor(() => expect(api.find('POST /v1/finance/quotes')).toHaveLength(1));
    expect(api.find('POST /v1/finance/quotes')[0]?.body).toMatchObject({
      site_id: 'paris',
      customer_id: 'C1',
      lines: [
        { description: 'Formation', quantity: 1000, unit_price_cents: 25000, vat_rate_bp: 2000 },
      ],
    });
    await waitFor(() => expect(currentSearch(router)).toContain('panel=quote'));
    expect(currentSearch(router)).not.toContain('modal');
  });

  it('edits a draft, downloads the PDF and sends it', async () => {
    const user = userEvent.setup();
    const createObjectURL = vi.fn(() => 'blob:x');
    vi.stubGlobal('URL', Object.assign(URL, { createObjectURL, revokeObjectURL: vi.fn() }));
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/quotes': page([quote()]),
      'GET /v1/finance/customers/C1': party(),
      'GET /v1/finance/quotes/Q1': quote(),
      'PATCH /v1/finance/quotes/Q1': quote({ version: 2, subject: 'Nouveau' }),
      'POST /v1/finance/quotes/Q1/status': quote({ version: 3, status: 'sent' }),
      'GET /v1/finance/quotes/Q1/pdf': () => new Response('pdf'),
    });
    render('/app/finance/quotes?panel=quote&id=Q1');
    const panel = await screen.findByRole('dialog', { name: 'Devis D-PARIS-2026-0001' });
    expect(await within(panel).findByRole('link', { name: 'EPITA' })).toBeInTheDocument();
    await user.click(within(panel).getByRole('button', { name: 'Modifier' }));
    const editor = await screen.findByRole('dialog', { name: 'Modifier le brouillon de devis' });
    const subject = within(editor).getByRole('textbox', { name: 'Objet' });
    await user.clear(subject);
    await user.type(subject, 'Nouveau');
    await user.click(within(editor).getByRole('button', { name: 'Enregistrer le brouillon' }));
    await waitFor(() =>
      expect(api.find('PATCH /v1/finance/quotes/Q1')[0]?.body).toMatchObject({
        subject: 'Nouveau',
        site_id: 'paris',
      }),
    );
    await waitFor(() =>
      expect(
        screen.queryByRole('dialog', { name: /Modifier le brouillon/ }),
      ).not.toBeInTheDocument(),
    );
    await user.click(screen.getByRole('button', { name: 'Télécharger le PDF' }));
    await waitFor(() => expect(createObjectURL).toHaveBeenCalled());
    await user.click(await screen.findByRole('button', { name: 'Marquer comme envoyé' }));
    expect(await screen.findByRole('button', { name: 'Marquer comme refusé' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Supprimer' })).not.toBeInTheDocument();
  });

  it('previews the form without saving it', async () => {
    const user = userEvent.setup();
    const createObjectURL = vi.fn(() => 'blob:preview');
    vi.stubGlobal('URL', Object.assign(URL, { createObjectURL, revokeObjectURL: vi.fn() }));
    let down = true;
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/quotes': page([]),
      'GET /v1/finance/customers/C1': party(),
      'GET /v1/finance/quotes/Q1': quote(),
      'POST /v1/finance/quotes/preview': () =>
        down ? problem(503, 'store_unavailable') : new Response('pdf'),
    });
    render('/app/finance/quotes?modal=quote-edit&doc=Q1');
    const editor = await screen.findByRole('dialog', { name: 'Modifier le brouillon de devis' });
    const price = await within(editor).findByLabelText('Prix unitaire HT, ligne 1');
    await user.clear(price);
    await user.type(price, 'x');
    await user.click(within(editor).getByRole('button', { name: 'Aperçu' }));
    expect(api.find('POST /v1/finance/quotes/preview')).toHaveLength(0);
    await user.clear(price);
    await user.type(price, '99');
    await user.click(within(editor).getByRole('button', { name: 'Aperçu' }));
    const preview = await screen.findByRole('dialog', { name: 'Aperçu du document' });
    expect(await within(preview).findByRole('alert')).toBeInTheDocument();
    await user.click(within(preview).getByRole('button', { name: /Fermer/ }));
    down = false;
    await user.click(await screen.findByRole('button', { name: 'Aperçu' }));
    expect(await screen.findByTitle('Aperçu du document')).toHaveAttribute('src', 'blob:preview');
    expect(api.find('POST /v1/finance/quotes/preview')[1]?.body).toMatchObject({
      lines: [{ unit_price_cents: 9900 }],
    });
    expect(api.find('PATCH /v1/finance/quotes/Q1')).toHaveLength(0);
  });

  it('converts a signed quote and reports conflicts', async () => {
    const user = userEvent.setup();
    let fail = true;
    mockApi({
      ...financeBase,
      'GET /v1/finance/quotes': page([]),
      'GET /v1/finance/quotes/Q1': quote({ status: 'signed', customer_id: undefined }),
      'POST /v1/finance/quotes/Q1/convert': () =>
        fail
          ? problem(409, 'quote_converted')
          : { quote: quote({ status: 'signed', invoice_id: 'I1' }), invoice: invoice() },
    });
    const { router } = render('/app/finance/quotes?panel=quote&id=Q1', [
      ...Q,
      Permissions.invoiceCreate,
    ]);
    await user.click(await screen.findByRole('button', { name: 'Convertir en facture' }));
    expect(screen.getByText('Non renseigné')).toBeInTheDocument();
    expect(await screen.findByText('Ce devis a déjà été converti en facture.')).toBeInTheDocument();
    fail = false;
    await user.click(screen.getByRole('button', { name: 'Convertir en facture' }));
    await waitFor(() => expect(router.state.location.pathname).toBe('/app/finance/invoices'));
    expect(currentSearch(router)).toContain('id=I1');
  });

  it('deletes a draft quote', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/quotes': page([]),
      'GET /v1/finance/quotes/Q1': quote({ customer_id: undefined }),
      'DELETE /v1/finance/quotes/Q1': noContent(),
    });
    const { router } = render('/app/finance/quotes?panel=quote&id=Q1');
    await user.click(await screen.findByRole('button', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', {
      name: 'Supprimer ce brouillon de devis ?',
    });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/finance/quotes/Q1')).toHaveLength(1));
    await waitFor(() => expect(currentSearch(router)).not.toContain('panel'));
  });

  it('is read-only for readers', async () => {
    mockApi({
      ...financeBase,
      'GET /v1/finance/quotes': page([]),
      'GET /v1/finance/quotes/Q1': quote({ customer_id: undefined, project_id: 'p1' }),
      'GET /v1/projects/p1': problem(404, 'not_found'),
    });
    render('/app/finance/quotes?panel=quote&id=Q1', [Permissions.quoteRead]);
    expect(await screen.findByText('Découpe laser')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Marquer comme envoyé' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Modifier' })).not.toBeInTheDocument();
    expect(screen.getByRole('region', { name: 'Totaux enregistrés' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'p1' })).toBeInTheDocument();
  });

  it.each([true, false])(
    'links the order it comes from to its readers only (%s)',
    async (reader) => {
      mockApi({
        ...financeBase,
        'GET /v1/finance/quotes': page([quote()]),
        'GET /v1/finance/quotes/Q1': quote({ order_id: 'O1' }),
        'GET /v1/finance/customers/C1': party(),
      });
      render('/app/finance/quotes?panel=quote&id=Q1', [
        ...TREASURER,
        ...(reader ? [Permissions.salesOrderRead] : []),
      ]);
      const panel = await screen.findByRole('dialog', { name: /Devis/ });
      await within(panel).findByText('EPITA');
      const link = within(panel).queryByRole('link', { name: 'Voir la commande' });
      if (reader) {
        expect(link?.getAttribute('href')).toContain('/app/sales/orders');
        expect(link?.getAttribute('href')).toContain('id=O1');
      } else expect(link).not.toBeInTheDocument();
    },
  );
});
