import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { FinanceCategory } from '../../api/financeOpsTypes';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page } from '../../test/app';
import { chooseOption } from '../../test/fields';
import { financeBase, matchTx } from '../../test/financeFixtures';
import { renderWithRouter } from '../../test/router';
import { PaymentsPage } from './PaymentsPage';

vi.setConfig({ testTimeout: 90_000 });

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const categories: FinanceCategory[] = [
  {
    id: 'frais-bancaires',
    group: 'Charges de gestion courante',
    name: 'Frais bancaires',
    direction: 'debit',
    system: true,
  },
  {
    id: 'autres-abonnements',
    group: 'Charges de gestion courante',
    name: 'Autres abonnements',
    direction: 'debit',
    system: true,
  },
  {
    id: 'cotisations',
    group: 'Ventes et recettes',
    name: 'Cotisations',
    direction: 'credit',
    system: true,
  },
];

const provisional = matchTx({
  id: 'T9',
  amount_cents: -2500,
  counterparty: 'LCL',
  status: 'new',
  suggestions: [],
  category: 'frais-bancaires',
  category_reviewed: false,
  category_suggestions: [{ id: 'frais-bancaires', score: 60, reason: 'keyword:frais bancaire' }],
});

async function openReconciliation(routes: Record<string, unknown>) {
  const api = mockApi({
    ...financeBase,
    'GET /v1/finance/payments': page([]),
    'GET /v1/finance/categories': { items: categories },
    'GET /v1/finance/bank-transactions': page([provisional]),
    ...routes,
  } as Parameters<typeof mockApi>[0]);
  const user = userEvent.setup();
  renderWithRouter(<PaymentsPage />, {
    url: '/app/finance/payments',
    permissions: [Permissions.paymentConfirm, Permissions.paymentRead],
  });
  await user.click(await screen.findByRole('tab', { name: 'Rapprochement bancaire' }));
  return { api, user };
}

describe('bank transaction categories', () => {
  it('shows the provisional category and validates it', async () => {
    const { api, user } = await openReconciliation({
      'PUT /v1/finance/bank-transactions/T9/category': noContent(),
    });
    expect(await screen.findByText('Frais bancaires')).toBeInTheDocument();
    expect(screen.getByText('Provisoire')).toBeInTheDocument();
    expect(api.find('GET /v1/finance/categories')[0]?.query.get('site')).toBe('paris');
    await user.click(screen.getByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Valider la catégorie' }));
    const dialog = await screen.findByRole('dialog', { name: 'Valider la catégorie ?' });
    await user.click(within(dialog).getByRole('button', { name: 'Valider la catégorie' }));
    await waitFor(() =>
      expect(api.find('PUT /v1/finance/bank-transactions/T9/category')[0]?.body).toEqual({
        category: 'frais-bancaires',
      }),
    );
  });

  it('corrects the category among the ones fitting the direction', async () => {
    const { api, user } = await openReconciliation({
      'PUT /v1/finance/bank-transactions/T9/category': noContent(),
    });
    await screen.findByText('Provisoire');
    await user.click(screen.getByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Catégoriser' }));
    await screen.findByRole('dialog', { name: 'Catégorie de la transaction' });
    await user.click(await screen.findByRole('button', { name: /Catégorie/ }));
    expect(screen.queryByRole('option', { name: /Cotisations/ })).not.toBeInTheDocument();
    await user.click(await screen.findByRole('option', { name: /Autres abonnements/ }));
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(api.find('PUT /v1/finance/bank-transactions/T9/category')[0]?.body).toEqual({
        category: 'autres-abonnements',
      }),
    );
  });

  it('creates a custom category', async () => {
    const { api, user } = await openReconciliation({
      'POST /v1/finance/categories': {
        id: 'C1',
        group: 'Activités',
        name: 'Atelier bois',
        direction: 'both',
        system: false,
      },
    });
    await user.click(await screen.findByRole('button', { name: 'Nouvelle catégorie' }));
    const dialog = await screen.findByRole('dialog', { name: 'Nouvelle catégorie de transaction' });
    await user.click(within(dialog).getByRole('button', { name: 'Créer' }));
    expect(await within(dialog).findAllByText(/obligatoire|requis/i)).not.toHaveLength(0);
    expect(api.find('POST /v1/finance/categories')).toHaveLength(0);
    await user.type(within(dialog).getByRole('textbox', { name: /Nom/ }), 'Atelier bois');
    await user.type(within(dialog).getByRole('textbox', { name: /Groupe/ }), 'Activités');
    await user.click(within(dialog).getByRole('button', { name: 'Créer' }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/categories')[0]?.body).toEqual({
        group: 'Activités',
        name: 'Atelier bois',
        direction: 'both',
      }),
    );
    expect(api.find('POST /v1/finance/categories')[0]?.query.get('site')).toBe('paris');
  });

  it('reclassifies the history page by page', async () => {
    let calls = 0;
    const { api, user } = await openReconciliation({
      'POST /v1/finance/bank-transactions/reclassify': () =>
        ++calls === 1
          ? { items: [{ id: 'a' }, { id: 'b' }], next_cursor: 'c1' }
          : { items: [{ id: 'c' }] },
    });
    await user.click(await screen.findByRole('button', { name: "Reclasser l'historique" }));
    const dialog = await screen.findByRole('dialog', { name: "Reclasser l'historique ?" });
    await user.click(within(dialog).getByRole('button', { name: "Reclasser l'historique" }));
    await waitFor(() =>
      expect(api.find('POST /v1/finance/bank-transactions/reclassify')).toHaveLength(2),
    );
    const [first, second] = api.find('POST /v1/finance/bank-transactions/reclassify');
    expect(first?.query.get('cursor')).toBeNull();
    expect(second?.query.get('cursor')).toBe('c1');
    expect(second?.query.get('site')).toBe('paris');
  });

  it('lists the transactions to review', async () => {
    const { api, user } = await openReconciliation({});
    await chooseOption(user, 'Statut', 'À revoir');
    await waitFor(() =>
      expect(
        api
          .find('GET /v1/finance/bank-transactions')
          .some((c) => c.query.get('review') === 'pending' && !c.query.has('status')),
      ).toBe(true),
    );
  });
});
