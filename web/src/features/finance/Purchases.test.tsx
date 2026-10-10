import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page } from '../../test/app';
import { chooseOption } from '../../test/fields';
import { budget, financeBase, line, party, payment, purchase } from '../../test/financeFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { PurchasesPage } from './PurchasesPage';

vi.setConfig({ testTimeout: 90_000 });

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const item = { id: 'item-1', name: 'PLA noir', short_code: 'AB12', unit: 'kg', kind: 'consumable' };

function render(url: string, permissions: string[]) {
  return renderWithRouter(<PurchasesPage />, { url, permissions });
}

describe('PurchasesPage', () => {
  it('opens the approval queue for approvers and switches scope', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...financeBase, 'GET /v1/finance/purchases': page([purchase()]) });
    render('/app/finance/purchases', [Permissions.purchaseApprove, Permissions.purchaseRequest]);
    expect(await screen.findByRole('rowheader', { name: 'Filament PLA' })).toBeInTheDocument();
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
    await chooseOption(user, 'Statut', 'Reçu');
    await waitFor(() =>
      expect(
        api.find('GET /v1/finance/purchases').some((c) => c.query.get('status') === 'received'),
      ).toBe(true),
    );
    await user.type(screen.getByRole('searchbox', { name: 'Rechercher' }), 'bois');
    await waitFor(() =>
      expect(api.find('GET /v1/finance/purchases').at(-1)?.query.get('q')).toBe('bois'),
    );
  });

  it('requests a purchase with a budget, a supplier and a stock item', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/purchases': page([]),
      'GET /v1/finance/budgets': page([budget()]),
      'GET /v1/finance/suppliers': page([party({ id: 'S1', name: 'Filimprimante' })]),
      'GET /v1/finance/suppliers/S1': party({ id: 'S1', name: 'Filimprimante' }),
      'GET /v1/inventory/items': page([item]),
      'GET /v1/inventory/items/item-1': item,
      'POST /v1/finance/purchases': purchase(),
      'GET /v1/finance/purchases/PU1': purchase(),
    });
    const { router } = render('/app/finance/purchases?modal=purchase-edit&doc=new', [
      Permissions.purchaseRequest,
      Permissions.supplierRead,
    ]);
    const dialog = await screen.findByRole('dialog', { name: "Demande d'achat" });
    await chooseOption(user, /Choisir/, 'Paris');
    await user.type(within(dialog).getByRole('textbox', { name: /^Titre/ }), 'Filament');
    await chooseOption(user, /Budget/, 'Fonctionnement');
    await user.type(within(dialog).getByRole('combobox', { name: 'Fournisseur' }), 'Fi');
    await user.click(await screen.findByRole('option', { name: /Filimprimante/ }));
    await user.type(
      within(dialog).getByRole('combobox', { name: 'Article du stock (facultatif)' }),
      'PLA',
    );
    await user.click(await screen.findByRole('option', { name: /PLA noir/ }));
    expect(within(dialog).getByLabelText('Désignation, ligne 1')).toHaveValue('PLA noir');
    await user.type(within(dialog).getByLabelText('Prix unitaire HT, ligne 1'), '25');
    await user.click(within(dialog).getByRole('button', { name: 'Envoyer la demande' }));
    await waitFor(() => expect(api.find('POST /v1/finance/purchases')).toHaveLength(1));
    expect(api.find('POST /v1/finance/purchases')[0]?.body).toMatchObject({
      site_id: 'paris',
      title: 'Filament',
      budget_id: 'B1',
      supplier_id: 'S1',
      lines: [{ description: 'PLA noir', unit: 'kg', item_id: 'item-1', unit_price_cents: 2500 }],
    });
    await waitFor(() => expect(currentSearch(router)).toContain('panel=purchase'));
  });

  it('lets an approver approve with a comment', async () => {
    const user = userEvent.setup();
    let current = purchase();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/purchases': page([]),
      'GET /v1/finance/purchases/PU1': () => current,
      'POST /v1/finance/purchases/PU1/approve': () => {
        current = purchase({
          version: 2,
          status: 'approved',
          approved_by: 'kc-1',
          approved_at: '2026-10-02T10:00:00Z',
          decision_comment: 'OK',
        });
        return current;
      },
    });
    render('/app/finance/purchases?panel=purchase&id=PU1', [Permissions.purchaseApprove]);
    expect(await screen.findByRole('dialog', { name: 'Filament PLA' })).toBeInTheDocument();
    expect(await screen.findByRole('listitem', { current: 'step' })).toHaveTextContent('Demandé');
    await user.click(screen.getByRole('button', { name: 'Décision' }));
    const decision = await screen.findByRole('dialog', { name: 'Décision' });
    await user.type(within(decision).getByRole('textbox', { name: 'Commentaire' }), 'OK');
    await user.click(within(decision).getByRole('button', { name: 'Approuver' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/purchases/PU1/approve')[0]?.body).toEqual({
        comment: 'OK',
      }),
    );
    expect(await screen.findByText('OK')).toBeInTheDocument();
    expect(
      await screen.findByRole('button', { name: 'Marquer comme commandé' }),
    ).toBeInTheDocument();
  });

  it('lets the requester edit, order, receive and cancel', async () => {
    const user = userEvent.setup();
    let current = purchase({ requested_by: 'kc-1' });
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/purchases': page([]),
      'GET /v1/finance/purchases/PU1': () => current,
      'GET /v1/finance/budgets': page([]),
      'GET /v1/inventory/items/item-1': item,
      'PATCH /v1/finance/purchases/PU1': () => {
        current = purchase({ version: 2, requested_by: 'kc-1', status: 'approved' });
        return current;
      },
      'POST /v1/finance/purchases/PU1/order': () => {
        current = purchase({ version: 3, requested_by: 'kc-1', status: 'ordered' });
        return current;
      },
      'POST /v1/finance/purchases/PU1/receive': () => {
        current = purchase({
          version: 4,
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
        });
        return current;
      },
    });
    render('/app/finance/purchases?panel=purchase&id=PU1', [Permissions.purchaseRequest]);
    await user.click(await screen.findByRole('button', { name: 'Modifier' }));
    const editor = await screen.findByRole('dialog', { name: 'Filament PLA' });
    await waitFor(() => expect(within(editor).getByRole('button', { name: 'Enregistrer' })));
    await user.click(within(editor).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find('PATCH /v1/finance/purchases/PU1')[0]?.body).toMatchObject({
        site_id: 'paris',
      }),
    );
    await user.click(await screen.findByRole('button', { name: 'Marquer comme commandé' }));
    const order = await screen.findByRole('dialog', { name: /comme commandé \?/ });
    await user.click(within(order).getByRole('button', { name: 'Marquer comme commandé' }));
    await waitFor(() => expect(api.find('POST /v1/finance/purchases/PU1/order')).toHaveLength(1));

    await user.click(await screen.findByRole('button', { name: 'Enregistrer une réception' }));
    const receive = await screen.findByRole('dialog', { name: 'Enregistrer une réception' });
    expect(within(receive).getByText(/ajouté au stock/)).toBeInTheDocument();
    const qty = within(receive).getByRole('textbox', { name: 'Quantité reçue : PLA noir' });
    expect(qty).toHaveValue('2');
    await user.clear(qty);
    await user.type(qty, '3');
    await user.click(within(receive).getByRole('button', { name: 'Enregistrer la réception' }));
    expect(within(receive).getByRole('alert')).toHaveTextContent('Entre 0 et 2.');
    await user.clear(qty);
    await user.type(qty, '1,5');
    await user.click(within(receive).getByRole('button', { name: 'Enregistrer la réception' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/purchases/PU1/receive')[0]?.body).toEqual({
        lines: [{ line_id: 'L1', quantity_milli: 1500 }],
      }),
    );
    expect(await screen.findByRole('listitem', { current: 'step' })).toHaveTextContent(
      'Partiellement reçu',
    );
    expect(screen.queryByRole('button', { name: "Annuler l'achat" })).not.toBeInTheDocument();
  });

  it('cancels a requested purchase', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/purchases': page([]),
      'GET /v1/finance/purchases/PU1': purchase({ requested_by: 'kc-1' }),
      'POST /v1/finance/purchases/PU1/cancel': purchase({ status: 'cancelled' }),
    });
    render('/app/finance/purchases?panel=purchase&id=PU1', [Permissions.purchaseRequest]);
    await user.click(await screen.findByRole('button', { name: "Annuler l'achat" }));
    const confirm = await screen.findByRole('dialog', { name: 'Annuler cet achat ?' });
    await user.click(within(confirm).getByRole('button', { name: "Annuler l'achat" }));
    await waitFor(() => expect(api.find('POST /v1/finance/purchases/PU1/cancel')).toHaveLength(1));
  });

  it('records the supplier invoice with its file then the payment', async () => {
    const user = userEvent.setup();
    let current = purchase({ status: 'received', approved_by: 'kc-3' });
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/purchases': page([]),
      'GET /v1/finance/purchases/PU1': () => current,
      'POST /v1/files': { id: 'F1' },
      'POST /v1/finance/purchases/PU1/invoice': () => {
        current = purchase({
          version: 2,
          status: 'invoiced',
          supplier_invoice_ref: 'FA-1',
          supplier_invoice_file_id: 'F1',
        });
        return current;
      },
      'POST /v1/finance/payments': payment(),
      'GET /v1/files/F1/url': { url: 'https://s3/f', variant: 'original', expires_at: '' },
    });
    const open = vi.spyOn(window, 'open').mockImplementation(() => null);
    render('/app/finance/purchases?panel=purchase&id=PU1', [
      Permissions.purchaseApprove,
      Permissions.paymentRecord,
    ]);
    await user.click(
      await screen.findByRole('button', { name: 'Enregistrer la facture fournisseur' }),
    );
    const dialog = await screen.findByRole('dialog', {
      name: 'Enregistrer la facture fournisseur',
    });
    await user.click(
      within(dialog).getByRole('button', { name: 'Enregistrer la facture fournisseur' }),
    );
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(
      within(dialog).getByRole('textbox', { name: /Référence de la facture/ }),
      'FA-1',
    );
    const input = document.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input, new File(['%PDF'], 'fa.pdf', { type: 'application/pdf' }));
    await user.click(
      within(dialog).getByRole('button', { name: 'Enregistrer la facture fournisseur' }),
    );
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
    const pay = await screen.findByRole('dialog', { name: 'Enregistrer le paiement' });
    await user.click(within(pay).getByRole('button', { name: 'Enregistrer un paiement' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/payments')[0]?.body).toMatchObject({
        incoming: false,
        allocations: [{ kind: 'purchase', id: 'PU1', amount_cents: 12000 }],
      }),
    );
  });
});
