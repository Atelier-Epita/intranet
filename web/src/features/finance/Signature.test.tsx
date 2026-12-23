import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Invoice, Quote } from '../../api/financeTypes';
import { mockApi, page, problem } from '../../test/app';
import { financeBase, issued, party, quote, TREASURER } from '../../test/financeFixtures';
import { renderWithRouter } from '../../test/router';
import { InvoicesPage } from './InvoicesPage';
import { QuotesPage } from './QuotesPage';

const session = (token: string) => ({
  token,
  signing_url: `https://sign.test/sign/${token}`,
  qr: 'data:image/png;base64,AA',
});
const signing = (...roles: ('atelier' | 'customer')[]) => ({
  roles,
  requested_by: 'kc-1',
  requested_at: '2026-10-07T10:00:00Z',
});
const signature = {
  file_id: 'F1',
  certificate_file_id: 'F2',
  signed_at: '2026-10-07T10:05:00Z',
};

const completed = () =>
  act(() => {
    window.dispatchEvent(
      new MessageEvent('message', {
        origin: 'https://sign.test',
        data: { action: 'document-completed' },
      }),
    );
  });

describe('quote signature', () => {
  function render(doc: Quote, routes: Record<string, unknown> = {}) {
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/quotes': page([]),
      'GET /v1/finance/customers/C1': party(),
      'GET /v1/finance/quotes/Q1': doc,
      ...routes,
    });
    renderWithRouter(<QuotesPage />, {
      url: '/app/finance/quotes?panel=quote&id=Q1',
      permissions: TREASURER,
    });
    return api;
  }

  it('requests the signature, then follows it until the quote is signed', async () => {
    const user = userEvent.setup();
    const pending = quote({
      status: 'sent',
      signing: signing('customer'),
      capabilities: { sign: true },
    });
    const api = render(quote({ status: 'sent', capabilities: { request_signature: true } }), {
      'POST /v1/finance/quotes/Q1/signature': pending,
      'GET /v1/finance/quotes/Q1/signature': {
        signers: [{ role: 'customer', session: session('t1') }],
      },
      'POST /v1/finance/quotes/Q1/signature/refresh': quote({ status: 'signed', signature }),
    });
    await user.click(await screen.findByRole('button', { name: 'Faire signer' }));
    const modal = await screen.findByRole('dialog', { name: 'Faire signer' });
    expect(within(modal).queryByLabelText(/côté Atelier/)).toBeNull();
    await user.type(within(modal).getByLabelText(/côté client/), ' Ada ');
    await user.click(within(modal).getByRole('button', { name: 'Préparer la signature' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/quotes/Q1/signature')[0]?.body).toEqual({
        customer_name: 'Ada',
      }),
    );
    expect(await screen.findByTitle('Client')).toHaveAttribute(
      'src',
      expect.stringContaining('https://sign.test/embed/sign/t1'),
    );
    completed();
    expect(await screen.findByRole('button', { name: 'Document signé (PDF)' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Certificat de signature' })).toBeVisible();
  });

  it('withdraws the request', async () => {
    const user = userEvent.setup();
    const api = render(
      quote({ status: 'sent', signing: signing('customer'), capabilities: { sign: true } }),
      {
        'GET /v1/finance/quotes/Q1/signature': () => problem(503, 'signature_unavailable'),
        'DELETE /v1/finance/quotes/Q1/signature': quote({
          status: 'sent',
          capabilities: { request_signature: true },
        }),
      },
    );
    expect(await screen.findByText(/momentanément indisponible/)).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Annuler la demande' }));
    const dialog = await screen.findByRole('dialog', { name: 'Annuler la demande' });
    await user.click(within(dialog).getByRole('button', { name: 'Annuler la demande' }));
    await waitFor(() => expect(api.find('DELETE /v1/finance/quotes/Q1/signature')).toHaveLength(1));
    expect(await screen.findByRole('button', { name: 'Faire signer' })).toBeVisible();
  });

  it('shows readers that a signature is in progress, without its links', async () => {
    const api = render(quote({ status: 'sent', signing: signing('customer'), capabilities: {} }));
    expect(await screen.findByText(/En attente de signature/)).toBeVisible();
    expect(api.find('GET /v1/finance/quotes/Q1/signature')).toHaveLength(0);
  });
});

describe('invoice signature', () => {
  function render(doc: Invoice, signers: unknown[]) {
    mockApi({
      ...financeBase,
      'GET /v1/finance/invoices': page([]),
      'GET /v1/finance/payments': page([]),
      'GET /v1/finance/customers/C1': party(),
      'GET /v1/finance/invoices/I1': doc,
      'GET /v1/finance/invoices/I1/signature': { signers },
    });
    renderWithRouter(<InvoicesPage />, {
      url: '/app/finance/invoices?panel=invoice&id=I1',
      permissions: TREASURER,
    });
  }
  const pending = issued({
    signing: signing('atelier', 'customer'),
    capabilities: { sign: true },
  });

  it('lets the requester sign for the Atelier and hand the customer link over', async () => {
    const user = userEvent.setup();
    render(pending, [
      { role: 'atelier', session: session('a') },
      { role: 'customer', session: session('c') },
    ]);
    expect(await screen.findByTitle("L'Atelier")).toBeInTheDocument();
    await user.click(screen.getByRole('tab', { name: 'Client' }));
    expect(await screen.findByTitle('Client')).toBeInTheDocument();
    await user.click(screen.getByRole('tab', { name: 'Sur un téléphone' }));
    expect(screen.getByAltText('QR code du lien de signature')).toBeVisible();
    expect(screen.getByRole('link', { name: 'Ouvrir la page de signature' })).toHaveAttribute(
      'href',
      'https://sign.test/sign/c',
    );
  });

  it('shows who signed and who must sign for the Atelier', async () => {
    const user = userEvent.setup();
    render(pending, [{ role: 'atelier' }, { role: 'customer', signed_at: '2026-10-07T10:05:00Z' }]);
    expect(await screen.findByText(/Seule la personne qui a demandé/)).toBeVisible();
    await user.click(screen.getByRole('tab', { name: 'Client' }));
    expect(await screen.findByText('Cette partie a signé.')).toBeVisible();
  });
});
