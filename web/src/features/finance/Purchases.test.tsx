import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, renderApp } from '../../test/app';
import { budget, financeBase, line, party, payment, purchase } from '../../test/financeFixtures';
import { routerMock } from '../../test/routerMock';
import { PurchaseDetailPage } from './PurchaseDetailPage';
import { PurchaseFormPage } from './PurchaseFormPage';
import { PurchasesPage } from './PurchasesPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const item = { id: 'item-1', name: 'PLA noir', short_code: 'AB12', unit: 'kg', kind: 'consumable' };

describe('PurchasesPage', () => {
  it('opens the approval queue for approvers and switches scope', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...financeBase, 'GET /v1/finance/purchases': page([purchase()]) });
    renderApp(<PurchasesPage />, {
      permissions: [Permissions.purchaseApprove, Permissions.purchaseRequest],
    });
    expect(await screen.findByRole('link', { name: 'Filament PLA' })).toBeInTheDocument();
    expect(api.calls.find((c) => c.path.endsWith('/purchases'))?.query.get('status')).toBe(
      'requested',
    );
    await user.click(screen.getByRole('button', { name: 'Mes demandes' }));
    await waitFor(() =>
      expect(
        api.find('GET /v1/finance/purchases').some((c) => c.query.get('mine') === 'true'),
      ).toBe(true),
    );
    await user.click(screen.getByRole('button', { name: 'Tous les achats' }));
    await user.selectOptions(screen.getByLabelText('Statut'), 'received');
    await waitFor(() =>
      expect(
        api.find('GET /v1/finance/purchases').some((c) => c.query.get('status') === 'received'),
      ).toBe(true),
    );
    await user.type(screen.getByLabelText('Rechercher'), 'bois');
    await waitFor(() =>
      expect(api.find('GET /v1/finance/purchases').at(-1)?.query.get('q')).toBe('bois'),
    );
  });
});

describe('PurchaseFormPage', () => {
  it('requests a purchase with a budget, a supplier and a stock item', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/budgets': page([budget()]),
      'GET /v1/finance/suppliers': page([party({ id: 'S1', name: 'Filimprimante' })]),
      'GET /v1/finance/suppliers/S1': party({ id: 'S1', name: 'Filimprimante' }),
      'GET /v1/inventory/items': page([item]),
      'GET /v1/inventory/items/item-1': item,
      'POST /v1/finance/purchases': purchase(),
    });
    renderApp(<PurchaseFormPage />, {
      permissions: [Permissions.purchaseRequest, Permissions.supplierRead],
    });
    await screen.findByRole('option', { name: 'Paris' });
    await user.selectOptions(screen.getByLabelText(/^Site/), 'paris');
    await user.type(screen.getByLabelText(/^Titre/), 'Filament');
    await user.selectOptions(await screen.findByLabelText('Budget'), 'B1');
    await user.type(screen.getByRole('combobox', { name: 'Fournisseur' }), 'Fi');
    await user.click(await screen.findByRole('option', { name: /Filimprimante/ }));
    await user.type(screen.getByLabelText('Rechercher un consommable, ligne 1'), 'PLA');
    await user.click(await screen.findByRole('button', { name: /PLA noir/ }));
    expect(screen.getByLabelText('Désignation, ligne 1')).toHaveValue('PLA noir');
    expect(await screen.findByText('PLA noir', { selector: 'span' })).toBeInTheDocument();
    await user.type(screen.getByLabelText('Prix unitaire HT, ligne 1'), '25');
    await user.click(screen.getByRole('button', { name: 'Envoyer la demande' }));
    await waitFor(() => expect(routerMock.navigate).toHaveBeenCalled());
    expect(api.find('POST /v1/finance/purchases')[0]?.body).toMatchObject({
      site_id: 'paris',
      title: 'Filament',
      budget_id: 'B1',
      supplier_id: 'S1',
      lines: [{ description: 'PLA noir', unit: 'kg', item_id: 'item-1', unit_price_cents: 2500 }],
    });
  });
});

describe('PurchaseDetailPage', () => {
  it('lets an approver approve with a comment', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/purchases/PU1': purchase(),
      'POST /v1/finance/purchases/PU1/approve': purchase({
        version: 2,
        status: 'approved',
        approved_by: 'kc-1',
        approved_at: '2026-10-02T10:00:00Z',
        decision_comment: 'OK',
      }),
    });
    renderApp(<PurchaseDetailPage id="PU1" />, { permissions: [Permissions.purchaseApprove] });
    expect(await screen.findByRole('heading', { name: 'Filament PLA' })).toBeInTheDocument();
    expect(screen.getByRole('listitem', { current: 'step' })).toHaveTextContent('Demandé');
    await user.type(screen.getByLabelText('Commentaire'), 'OK');
    await user.click(screen.getByRole('button', { name: 'Approuver' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/purchases/PU1/approve')[0]?.body).toEqual({
        comment: 'OK',
      }),
    );
    expect(await screen.findByText('Commentaire : OK')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Marquer comme commandé' })).toBeInTheDocument();
  });

  it('lets the requester edit, order, receive and cancel', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/purchases/PU1': purchase({ requested_by: 'kc-1' }),
      'GET /v1/finance/budgets': page([]),
      'GET /v1/inventory/items/item-1': item,
      'PATCH /v1/finance/purchases/PU1': purchase({
        version: 2,
        requested_by: 'kc-1',
        status: 'approved',
      }),
      'POST /v1/finance/purchases/PU1/receive': purchase({
        version: 3,
        requested_by: 'kc-1',
        status: 'partially_received',
        lines: [
          { ...line, id: 'L1', item_id: 'item-1', description: 'PLA noir', received_milli: 1500 },
        ],
        receipts: [
          {
            seq: 1,
            received_by: 'kc-1',
            received_at: '2026-10-05T10:00:00Z',
            lines: [{ line_id: 'L1', quantity_milli: 1500 }],
          },
        ],
      }),
    });
    renderApp(<PurchaseDetailPage id="PU1" />, { permissions: [Permissions.purchaseRequest] });
    await user.click(await screen.findByRole('button', { name: 'Modifier' }));
    await user.click(screen.getByRole('button', { name: 'Envoyer la demande' }));
    await waitFor(() =>
      expect(api.find('PATCH /v1/finance/purchases/PU1')[0]?.body).toMatchObject({
        site_id: 'paris',
      }),
    );
    await user.click(await screen.findByRole('button', { name: 'Enregistrer une réception' }));
    expect(screen.getByText(/ajouté au stock/)).toBeInTheDocument();
    const qty = screen.getByLabelText('Quantité reçue : PLA noir');
    expect(qty).toHaveValue('2');
    await user.clear(qty);
    await user.type(qty, '3');
    await user.click(screen.getByRole('button', { name: 'Enregistrer la réception' }));
    expect(screen.getByText('Entre 0 et 2.')).toBeInTheDocument();
    await user.clear(qty);
    await user.type(qty, '1,5');
    await user.click(screen.getByRole('button', { name: 'Enregistrer la réception' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/purchases/PU1/receive')[0]?.body).toEqual({
        lines: [{ line_id: 'L1', quantity_milli: 1500 }],
      }),
    );
    expect(await screen.findByRole('listitem', { current: 'step' })).toHaveTextContent(
      'Partiellement reçu',
    );
    expect(screen.queryByRole('button', { name: "Annuler l'achat" })).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Enregistrer une réception' })).toBeInTheDocument();
  });

  it('records the supplier invoice with its file then the payment', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/purchases/PU1': purchase({ status: 'received', approved_by: 'kc-3' }),
      'POST /v1/files': { id: 'F1' },
      'POST /v1/finance/purchases/PU1/invoice': purchase({
        version: 2,
        status: 'invoiced',
        supplier_invoice_ref: 'FA-1',
        supplier_invoice_file_id: 'F1',
      }),
      'POST /v1/finance/payments': payment(),
      'GET /v1/files/F1/url': { url: 'https://s3/f', variant: 'original', expires_at: '' },
    });
    const open = vi.spyOn(window, 'open').mockImplementation(() => null);
    renderApp(<PurchaseDetailPage id="PU1" />, {
      permissions: [Permissions.purchaseApprove, Permissions.paymentRecord],
    });
    await user.click(
      await screen.findByRole('button', { name: 'Enregistrer la facture fournisseur' }),
    );
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(screen.getByLabelText(/Référence de la facture/), 'FA-1');
    await user.upload(
      screen.getByLabelText('Fichier (PDF ou photo)'),
      new File(['%PDF'], 'fa.pdf', { type: 'application/pdf' }),
    );
    await user.click(screen.getByRole('button', { name: 'Enregistrer la facture fournisseur' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/purchases/PU1/invoice')[0]?.body).toMatchObject({
        file_id: 'F1',
        reference: 'FA-1',
      }),
    );
    expect(api.find('POST /v1/files')).toHaveLength(1);
    await user.click(await screen.findByRole('button', { name: 'Ouvrir le fichier' }));
    await waitFor(() => expect(open).toHaveBeenCalledWith('https://s3/f', '_blank', 'noopener'));
    await user.click(screen.getByRole('button', { name: 'Enregistrer le paiement' }));
    await user.click(screen.getByRole('button', { name: 'Enregistrer un paiement' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/payments')[0]?.body).toMatchObject({
        incoming: false,
        allocations: [{ kind: 'purchase', id: 'PU1', amount_cents: 12000 }],
      }),
    );
  });
});
