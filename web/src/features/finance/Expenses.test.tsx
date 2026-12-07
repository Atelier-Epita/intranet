import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { mockCamera, mockCanvas, removeCamera } from '../../test/camera';
import { chooseOption } from '../../test/fields';
import { expense, financeBase, payment } from '../../test/financeFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { ExpensesPage } from './ExpensesPage';

vi.setConfig({ testTimeout: 90_000 });

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  removeCamera();
});

function render(url: string, permissions: string[]) {
  return renderWithRouter(<ExpensesPage />, { url, permissions });
}

describe('ExpensesPage', () => {
  it('shows my claims, and the queue to approvers', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/expenses': page([expense({ requester_id: 'kc-1' })]),
    });
    render('/app/finance/expenses', [Permissions.expenseSubmit, Permissions.expenseApprove]);
    expect(await screen.findByRole('rowheader', { name: /Train Lyon/ })).toBeInTheDocument();
    expect(screen.getByText('(la vôtre)')).toBeInTheDocument();
    expect(api.calls.find((c) => c.path.endsWith('/expenses'))?.query.get('mine')).toBe('true');
    await user.click(screen.getByRole('button', { name: 'À approuver' }));
    await waitFor(() =>
      expect(
        api.find('GET /v1/finance/expenses').some((c) => c.query.get('status') === 'submitted'),
      ).toBe(true),
    );
    await user.click(screen.getByRole('button', { name: 'Toutes' }));
    await chooseOption(user, 'Statut', 'Remboursée');
    await waitFor(() =>
      expect(
        api.find('GET /v1/finance/expenses').some((c) => c.query.get('status') === 'reimbursed'),
      ).toBe(true),
    );
  });

  it('has no scope toggle for plain members', async () => {
    mockApi({ ...financeBase, 'GET /v1/finance/expenses': page([]) });
    render('/app/finance/expenses', [Permissions.expenseSubmit]);
    expect(await screen.findByText('Aucune note de frais.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'À approuver' })).not.toBeInTheDocument();
  });

  it('creates the claim, uploads the receipt photo, attaches it and submits', async () => {
    removeCamera();
    const user = userEvent.setup();
    const created = expense({ status: 'draft', requester_id: 'kc-1' });
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/expenses': page([]),
      'POST /v1/finance/expenses': created,
      'POST /v1/files': { id: 'F1' },
      'PATCH /v1/finance/expenses/E1': { ...created, receipt_file_ids: ['F1'] },
      'POST /v1/finance/expenses/E1/submit': { ...created, status: 'submitted' },
      'GET /v1/finance/expenses/E1': { ...created, status: 'submitted' },
    });
    const { router } = render('/app/finance/expenses?modal=expense-edit&doc=new', [
      Permissions.expenseSubmit,
    ]);
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle note de frais' });
    await user.click(within(dialog).getAllByRole('button', { name: /Site/ })[0] as HTMLElement);
    await user.click(await screen.findByRole('option', { name: 'Paris' }));
    await user.type(within(dialog).getByRole('textbox', { name: /^Titre/ }), 'Train Lyon');
    await chooseOption(user, 'Catégorie', 'Transport');
    await user.type(within(dialog).getByRole('textbox', { name: /Montant TTC/ }), '45');
    const input = document.querySelector('input[type="file"]') as HTMLInputElement;
    await user.upload(input, new File(['x'], 'ticket.jpg', { type: 'image/jpeg' }));
    expect(within(dialog).getByText(/ticket\.jpg/)).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Soumettre aux trésoriers' }));
    await waitFor(() => expect(api.find('POST /v1/finance/expenses/E1/submit')).toHaveLength(1));
    expect(api.find('POST /v1/finance/expenses')[0]?.body).toMatchObject({
      category: 'travel',
      amount_cents: 4500,
    });
    expect(api.find('PATCH /v1/finance/expenses/E1')[0]?.body).toMatchObject({
      receipt_file_ids: ['F1'],
    });
    await waitFor(() => expect(currentSearch(router)).toContain('panel=expense'));
  });

  it('takes the receipt with the live camera and saves a draft', async () => {
    mockCamera('ok');
    mockCanvas();
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/expenses': page([]),
      'POST /v1/finance/expenses': expense({ status: 'draft' }),
      'POST /v1/files': { id: 'F1' },
      'PATCH /v1/finance/expenses/E1': expense({ status: 'draft', receipt_file_ids: ['F1'] }),
      'GET /v1/finance/expenses/E1': expense({ status: 'draft' }),
    });
    render('/app/finance/expenses?modal=expense-edit&doc=new', [Permissions.expenseSubmit]);
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle note de frais' });
    await user.click(within(dialog).getAllByRole('button', { name: /Site/ })[0] as HTMLElement);
    await user.click(await screen.findByRole('option', { name: 'Paris' }));
    await user.type(within(dialog).getByRole('textbox', { name: /^Titre/ }), 'Repas');
    await user.type(within(dialog).getByRole('textbox', { name: /Montant TTC/ }), '12');
    await user.click(within(dialog).getByRole('button', { name: 'Ouvrir la caméra' }));
    const camera = await screen.findByRole('dialog', { name: 'Photographier le justificatif' });
    const shoot = within(camera).getByRole('button', { name: /Prendre/ });
    await waitFor(() => expect(shoot).not.toBeDisabled());
    await user.click(shoot);
    await waitFor(() => expect(within(dialog).getByText(/receipt\.jpg/)).toBeInTheDocument());
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer le brouillon' }));
    await waitFor(() => expect(api.find('PATCH /v1/finance/expenses/E1')).toHaveLength(1));
    expect(api.calls.some((c) => c.path.endsWith('/submit'))).toBe(false);
  });

  it('lets another treasurer approve after a step-up, never the requester', async () => {
    const user = userEvent.setup();
    let steppedUp = false;
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/expenses': page([]),
      'GET /v1/finance/expenses/E1': expense({ receipt_file_ids: ['F1'] }),
      'POST /v1/finance/expenses/E1/approve': () =>
        steppedUp ? expense({ status: 'approved' }) : problem(403, 'step_up_required'),
      'POST /v1/auth/step-up/challenge': { methods: ['totp'] },
      'POST /v1/auth/step-up/verify': () => {
        steppedUp = true;
        return noContent();
      },
    });
    render('/app/finance/expenses?panel=expense&id=E1', [Permissions.expenseApprove]);
    expect(
      await screen.findByRole('button', { name: 'Ouvrir le justificatif 1' }),
    ).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Décision' }));
    const decision = await screen.findByRole('dialog', { name: 'Décision' });
    await user.click(within(decision).getByRole('button', { name: 'Approuver' }));
    const stepUp = await screen.findByRole('dialog', { name: 'Valider votre identité' });
    await user.type(
      await within(stepUp).findByRole('textbox', { name: /Code de l'application/ }),
      '123456{Enter}',
    );
    await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Décision' })).toBeNull());
    expect(api.find('POST /v1/finance/expenses/E1/approve')).toHaveLength(2);
  });

  it('lets the requester edit and delete a draft', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/expenses': page([]),
      'GET /v1/finance/expenses/E1': expense({ requester_id: 'kc-1', status: 'draft' }),
      'DELETE /v1/finance/expenses/E1': noContent(),
    });
    render('/app/finance/expenses?panel=expense&id=E1', [
      Permissions.expenseApprove,
      Permissions.expenseSubmit,
    ]);
    expect(await screen.findByText('Aucun justificatif.')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Modifier' }));
    const editor = await screen.findByRole('dialog', { name: 'Train Lyon' });
    expect(await within(editor).findByRole('textbox', { name: /^Titre/ })).toHaveValue(
      'Train Lyon',
    );
    await user.click(within(editor).getByRole('button', { name: 'Annuler' }));
    await user.click(await screen.findByRole('button', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: 'Supprimer cette note de frais ?' });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/finance/expenses/E1')).toHaveLength(1));
  });

  it('submits a draft then shows the self-approval notice', async () => {
    const user = userEvent.setup();
    let current = expense({ requester_id: 'kc-1', status: 'draft' });
    mockApi({
      ...financeBase,
      'GET /v1/finance/expenses': page([]),
      'GET /v1/finance/expenses/E1': () => current,
      'POST /v1/finance/expenses/E1/submit': () => {
        current = expense({ requester_id: 'kc-1', version: 2 });
        return current;
      },
    });
    render('/app/finance/expenses?panel=expense&id=E1', [
      Permissions.expenseApprove,
      Permissions.expenseSubmit,
    ]);
    await user.click(await screen.findByRole('button', { name: 'Soumettre aux trésoriers' }));
    const confirm = await screen.findByRole('dialog', { name: 'Soumettre aux trésoriers' });
    await user.click(within(confirm).getByRole('button', { name: 'Soumettre aux trésoriers' }));
    expect(
      await screen.findByText('Vous ne pouvez pas approuver votre propre note de frais.'),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Décision' })).not.toBeInTheDocument();
  });

  it('records the reimbursement of an approved claim', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/expenses': page([]),
      'GET /v1/finance/expenses/E1': expense({ status: 'approved', decision_comment: 'Validé' }),
      'POST /v1/finance/payments': payment(),
    });
    render('/app/finance/expenses?panel=expense&id=E1', [Permissions.paymentRecord]);
    expect(await screen.findByText('Validé')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Enregistrer le remboursement' }));
    const pay = await screen.findByRole('dialog', { name: 'Enregistrer le remboursement' });
    await user.click(within(pay).getByRole('button', { name: 'Enregistrer un paiement' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/payments')[0]?.body).toMatchObject({
        incoming: false,
        amount_cents: 4500,
        allocations: [{ kind: 'expense', id: 'E1', amount_cents: 4500 }],
      }),
    );
  });
});
