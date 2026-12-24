import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { ReceivedInvoice } from '../../api/eInvoicing';
import { mockApi, page } from '../../test/app';
import { purchase, received, TREASURER } from '../../test/financeFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { chooseOption } from '../../test/ui';
import { ReceivedInvoicesPage } from './ReceivedInvoicesPage';

const PATH = '/v1/finance/received-invoices';

function render(doc: ReceivedInvoice, routes: Record<string, unknown> = {}) {
  const api = mockApi({ [`GET ${PATH}`]: page([doc]), [`GET ${PATH}/R1`]: doc, ...routes });
  const { router } = renderWithRouter(<ReceivedInvoicesPage />, {
    url: '/app/finance/received?panel=received&id=R1',
    permissions: TREASURER,
  });
  return { api, router };
}

const toProcess = received({ capabilities: { answer: true, attach: true } });

describe('ReceivedInvoicesPage', () => {
  it('lists, filters and opens the invoices', async () => {
    const user = userEvent.setup();
    const credit = received({ id: 'R2', credit_note: true, status: 'refused' });
    const api = mockApi({
      [`GET ${PATH}`]: page([toProcess, credit]),
      [`GET ${PATH}/R1`]: toProcess,
    });
    const { router } = renderWithRouter(<ReceivedInvoicesPage />, {
      url: '/app/finance/received',
      permissions: TREASURER,
    });
    expect(await screen.findByText(/-120,00/)).toBeVisible();
    await chooseOption(user, 'Statut', 'Refusée');
    await waitFor(() =>
      expect(api.find(`GET ${PATH}`).at(-1)?.query.get('status')).toBe('refused'),
    );
    await user.click(screen.getAllByText('FA-77')[0] as HTMLElement);
    await waitFor(() => expect(currentSearch(router)).toContain('id=R1'));
  });

  it('approves an invoice', async () => {
    const user = userEvent.setup();
    const { api } = render(toProcess, {
      [`POST ${PATH}/R1/answer`]: received({ status: 'approved', capabilities: {} }),
    });
    const panel = await screen.findByRole('dialog', { name: 'Facture reçue FA-77' });
    expect(await within(panel).findByText('Filament PLA')).toBeVisible();
    await user.click(within(panel).getByRole('button', { name: 'Approuver' }));
    const dialog = await screen.findByRole('dialog', { name: 'Approuver' });
    await user.click(within(dialog).getByRole('button', { name: 'Approuver' }));
    await waitFor(() =>
      expect(api.find(`POST ${PATH}/R1/answer`)[0]?.body).toEqual({ status: 'approved' }),
    );
    await waitFor(() =>
      expect(within(panel).queryByRole('button', { name: 'Approuver' })).toBeNull(),
    );
  });

  it('refuses with a reason, and asks for a message with another one', async () => {
    const user = userEvent.setup();
    const { api } = render(toProcess, {
      [`POST ${PATH}/R1/answer`]: received({ status: 'disputed', capabilities: {} }),
    });
    await user.click(await screen.findByRole('button', { name: 'Refuser' }));
    const refusal = await screen.findByRole('dialog', { name: 'Refuser' });
    await user.click(within(refusal).getByRole('button', { name: 'Refuser' }));
    expect(api.find(`POST ${PATH}/R1/answer`)).toHaveLength(0);
    await user.click(within(refusal).getByRole('button', { name: 'Annuler' }));

    await user.click(await screen.findByRole('button', { name: 'Signaler un litige' }));
    const dispute = await screen.findByRole('dialog', { name: 'Signaler un litige' });
    await chooseOption(user, /Motif/, 'Autre (à préciser)');
    await user.click(within(dispute).getByRole('button', { name: 'Signaler un litige' }));
    expect(api.find(`POST ${PATH}/R1/answer`)).toHaveLength(0);
    await user.type(within(dispute).getByLabelText(/Message/), 'Colis vide');
    await user.click(within(dispute).getByRole('button', { name: 'Signaler un litige' }));
    await waitFor(() =>
      expect(api.find(`POST ${PATH}/R1/answer`)[0]?.body).toEqual({
        status: 'disputed',
        reason: 'AUTRE',
        message: 'Colis vide',
      }),
    );
  });

  it('attaches an invoice to a purchase', async () => {
    const user = userEvent.setup();
    const { api } = render(toProcess, {
      'GET /v1/finance/purchases': page([purchase({ status: 'received' })]),
      'GET /v1/finance/purchases/PU1': purchase({ status: 'received' }),
      [`POST ${PATH}/R1/purchase`]: received({ purchase_id: 'PU1', capabilities: {} }),
    });
    await user.click(await screen.findByRole('button', { name: 'Rattacher à un achat' }));
    const modal = await screen.findByRole('dialog', { name: 'Rattacher à un achat' });
    await user.type(within(modal).getByRole('combobox'), 'Fil');
    await user.click(await screen.findByRole('option', { name: /Filament PLA/ }));
    await user.click(within(modal).getByRole('button', { name: 'Rattacher à un achat' }));
    await waitFor(() =>
      expect(api.find(`POST ${PATH}/R1/purchase`)[0]?.body).toEqual({ purchase_id: 'PU1' }),
    );
    expect(await screen.findByRole('link', { name: "Voir l'achat" })).toBeVisible();
  });

  it('shows an unreadable invoice, its files and a rejected answer', async () => {
    render(
      received({
        unreadable: true,
        readable_file_id: 'F2',
        problems: [{ message: 'Bad status' }],
        events: [{ code: '205', at: '2026-10-07T10:00:00Z', outgoing: true }],
        capabilities: {},
      }),
    );
    expect(await screen.findByText(/n'a pas pu être lu/)).toBeVisible();
    expect(screen.getByText('Bad status')).toBeVisible();
    expect(screen.getByText('Approuvée', { selector: 'li span' })).toBeVisible();
    expect(screen.getByRole('button', { name: "Fichier d'origine" })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Refuser' })).toBeNull();
  });
});
