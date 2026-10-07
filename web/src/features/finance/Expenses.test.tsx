import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { removeCamera } from '../../test/camera';
import { expense, financeBase, payment } from '../../test/financeFixtures';
import { routerMock } from '../../test/routerMock';
import { ExpenseDetailPage } from './ExpenseDetailPage';
import { ExpenseFormPage } from './ExpenseFormPage';
import { ExpensesPage } from './ExpensesPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

describe('ExpensesPage', () => {
  it('shows my claims, and the queue to approvers', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/expenses': page([expense({ requester_id: 'kc-1' })]),
    });
    renderApp(<ExpensesPage />, {
      permissions: [Permissions.expenseSubmit, Permissions.expenseApprove],
    });
    expect(await screen.findByRole('link', { name: 'Train Lyon' })).toBeInTheDocument();
    expect(screen.getByText('(la vôtre)')).toBeInTheDocument();
    expect(api.calls.find((c) => c.path.endsWith('/expenses'))?.query.get('mine')).toBe('true');
    await user.click(screen.getByRole('button', { name: 'À approuver' }));
    await waitFor(() =>
      expect(
        api.find('GET /v1/finance/expenses').some((c) => c.query.get('status') === 'soumise'),
      ).toBe(true),
    );
    await user.click(screen.getByRole('button', { name: 'Toutes' }));
    await user.selectOptions(screen.getByLabelText('Statut'), 'remboursee');
    await waitFor(() =>
      expect(
        api.find('GET /v1/finance/expenses').some((c) => c.query.get('status') === 'remboursee'),
      ).toBe(true),
    );
  });

  it('has no scope toggle for plain members', async () => {
    mockApi({ ...financeBase, 'GET /v1/finance/expenses': page([]) });
    renderApp(<ExpensesPage />, { permissions: [Permissions.expenseSubmit] });
    expect(await screen.findByText('Aucune note de frais.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'À approuver' })).not.toBeInTheDocument();
  });
});

describe('ExpenseFormPage', () => {
  it('creates the claim, uploads the receipt photo, attaches it and submits', async () => {
    removeCamera();
    const user = userEvent.setup();
    const created = expense({ status: 'brouillon', requester_id: 'kc-1' });
    const api = mockApi({
      ...financeBase,
      'POST /v1/finance/expenses': created,
      'POST /v1/files': { id: 'F1' },
      'PATCH /v1/finance/expenses/E1': { ...created, receipt_file_ids: ['F1'] },
      'POST /v1/finance/expenses/E1/submit': { ...created, status: 'soumise' },
    });
    renderApp(<ExpenseFormPage />, { permissions: [Permissions.expenseSubmit] });
    await screen.findByRole('option', { name: 'Paris' });
    await user.selectOptions(screen.getByLabelText(/^Site/), 'paris');
    await user.type(screen.getByLabelText(/^Titre/), 'Train Lyon');
    await user.selectOptions(screen.getByLabelText('Catégorie'), 'transport');
    await user.type(screen.getByLabelText(/Montant TTC/), '45');
    await user.upload(
      screen.getByLabelText('Photo du justificatif (facultative)'),
      new File(['x'], 'ticket.jpg', { type: 'image/jpeg' }),
    );
    expect(screen.getByText('Justificatif prêt : ticket.jpg')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Soumettre aux trésoriers' }));
    await waitFor(() => expect(api.find('POST /v1/finance/expenses/E1/submit')).toHaveLength(1));
    expect(api.find('POST /v1/finance/expenses')[0]?.body).toMatchObject({
      category: 'transport',
      amount_cents: 4500,
    });
    expect(api.find('PATCH /v1/finance/expenses/E1')[0]?.body).toMatchObject({
      receipt_file_ids: ['F1'],
    });
    expect(routerMock.navigate).toHaveBeenCalledWith({
      to: '/app/finances/notes-de-frais/$expenseId',
      params: { expenseId: 'E1' },
    });
  });

  it('saves a draft without photo', async () => {
    removeCamera();
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'POST /v1/finance/expenses': expense({ status: 'brouillon' }),
    });
    renderApp(<ExpenseFormPage />, { permissions: [Permissions.expenseSubmit] });
    await screen.findByRole('option', { name: 'Paris' });
    await user.selectOptions(screen.getByLabelText(/^Site/), 'paris');
    await user.type(screen.getByLabelText(/^Titre/), 'Repas');
    await user.type(screen.getByLabelText(/Montant TTC/), '12');
    await user.click(screen.getByRole('button', { name: 'Enregistrer le brouillon' }));
    await waitFor(() => expect(routerMock.navigate).toHaveBeenCalled());
    expect(api.find('POST /v1/files')).toHaveLength(0);
    expect(api.calls.some((c) => c.path.endsWith('/submit'))).toBe(false);
  });
});

describe('ExpenseDetailPage', () => {
  it('lets another treasurer approve, never the requester', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/expenses/E1': expense({ receipt_file_ids: ['F1'] }),
      'POST /v1/finance/expenses/E1/approve': () => problem(403, 'step_up_required'),
    });
    renderApp(<ExpenseDetailPage id="E1" />, { permissions: [Permissions.expenseApprove] });
    expect(
      await screen.findByRole('button', { name: 'Ouvrir le justificatif 1' }),
    ).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Approuver' }));
    expect(await screen.findByRole('link', { name: /clé d'accès/ })).toBeInTheDocument();
    expect(api.find('POST /v1/finance/expenses/E1/approve')).toHaveLength(1);
  });

  it('shows the self-approval notice and the requester actions', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/expenses/E1': expense({ requester_id: 'kc-1', status: 'brouillon' }),
      'POST /v1/finance/expenses/E1/submit': expense({ requester_id: 'kc-1', version: 2 }),
      'DELETE /v1/finance/expenses/E1': noContent(),
    });
    renderApp(<ExpenseDetailPage id="E1" />, {
      permissions: [Permissions.expenseApprove, Permissions.expenseSubmit],
    });
    expect(await screen.findByText('Aucun justificatif.')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Modifier' }));
    expect(screen.getByLabelText(/^Titre/)).toHaveValue('Train Lyon');
    await user.click(screen.getByRole('button', { name: 'Supprimer' }));
    await user.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/finance/expenses/E1')).toHaveLength(1));
  });

  it('submits a draft then shows the self-approval notice', async () => {
    const user = userEvent.setup();
    mockApi({
      ...financeBase,
      'GET /v1/finance/expenses/E1': expense({ requester_id: 'kc-1', status: 'brouillon' }),
      'POST /v1/finance/expenses/E1/submit': expense({ requester_id: 'kc-1', version: 2 }),
    });
    renderApp(<ExpenseDetailPage id="E1" />, {
      permissions: [Permissions.expenseApprove, Permissions.expenseSubmit],
    });
    await user.click(await screen.findByRole('button', { name: 'Soumettre aux trésoriers' }));
    expect(
      await screen.findByText('Vous ne pouvez pas approuver votre propre note de frais.'),
    ).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Approuver' })).not.toBeInTheDocument();
  });

  it('records the reimbursement of an approved claim', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/expenses/E1': expense({ status: 'approuvee', decision_comment: 'Validé' }),
      'POST /v1/finance/payments': payment(),
    });
    renderApp(<ExpenseDetailPage id="E1" />, { permissions: [Permissions.paymentRecord] });
    expect(await screen.findByText('Commentaire : Validé')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Enregistrer le remboursement' }));
    await user.click(screen.getByRole('button', { name: 'Enregistrer un paiement' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/payments')[0]?.body).toMatchObject({
        incoming: false,
        amount_cents: 4500,
        allocations: [{ kind: 'expense', id: 'E1', amount_cents: 4500 }],
      }),
    );
  });
});
