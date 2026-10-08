import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { financeBase, party } from '../../test/financeFixtures';
import { routerMock } from '../../test/routerMock';
import { PartiesPage } from './PartiesPage';
import { PartyFormPage } from './PartyFormPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

describe('PartiesPage', () => {
  it('lists customers, searches and filters by kind', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...financeBase, 'GET /v1/finance/customers': page([party()], 'n') });
    renderApp(<PartiesPage party="customers" />, { permissions: [Permissions.customerCreate] });
    expect(await screen.findByRole('link', { name: 'EPITA' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Nouveau client' })).toBeInTheDocument();
    await user.type(screen.getByLabelText('Rechercher'), 'epi');
    await user.selectOptions(screen.getByLabelText('Type'), 'administration');
    await waitFor(() =>
      expect(
        api.calls.some(
          (c) => c.query.get('q') === 'epi' && c.query.get('kind') === 'administration',
        ),
      ).toBe(true),
    );
  });

  it('hides creation without permission and shows an empty state', async () => {
    mockApi({ ...financeBase, 'GET /v1/finance/suppliers': page([]) });
    renderApp(<PartiesPage party="suppliers" />);
    expect(await screen.findByText('Aucun résultat.')).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Nouveau fournisseur' })).not.toBeInTheDocument();
  });
});

describe('PartyFormPage', () => {
  it('validates then creates a customer linked to a member', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'POST /v1/finance/customers': party(),
      'GET /v1/members/directory': (c: { query: URLSearchParams }) =>
        page([{ id: 'kc-9', display_name: c.query.get('ids') ? 'Grace Hopper' : 'Grace Hopper' }]),
    });
    renderApp(<PartyFormPage party="customers" />);
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(screen.getByLabelText(/Raison sociale/), 'EPITA');
    await user.type(screen.getByLabelText('SIRET'), '123');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByText('Le SIRET compte 14 chiffres.')).toBeInTheDocument();
    await user.clear(screen.getByLabelText('SIRET'));
    await user.type(screen.getByLabelText('Rechercher un membre'), 'gra');
    await user.click(await screen.findByRole('button', { name: 'Lier' }));
    expect(await screen.findByText('Lié à Grace Hopper')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({ to: '/app/finance/customers' }),
    );
    expect(api.find('POST /v1/finance/customers')[0]?.body).toMatchObject({
      name: 'EPITA',
      user_id: 'kc-9',
      kind: 'entreprise',
    });
  });

  it('edits and deletes a supplier, showing server errors', async () => {
    const user = userEvent.setup();
    let fail = true;
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/suppliers/S1': party({
        id: 'S1',
        name: 'Leroy',
        kind: 'particulier',
        siret: undefined,
      }),
      'PUT /v1/finance/suppliers/S1': () =>
        fail ? problem(422, 'validation_failed', { fields: { name: 'max' } }) : party(),
      'DELETE /v1/finance/suppliers/S1': noContent(),
    });
    renderApp(<PartyFormPage party="suppliers" id="S1" />, {
      permissions: [Permissions.supplierUpdate, Permissions.supplierDelete],
    });
    expect(await screen.findByRole('heading', { name: /Leroy/ })).toBeInTheDocument();
    expect(screen.queryByLabelText('SIRET')).not.toBeInTheDocument();
    expect(screen.queryByText('Rechercher un membre')).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(await screen.findByText('Valeur trop longue.')).toBeInTheDocument();
    fail = false;
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PUT /v1/finance/suppliers/S1')).toHaveLength(2));
    await user.click(screen.getByRole('button', { name: 'Supprimer' }));
    await user.click(screen.getByRole('button', { name: 'Confirmer : Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/finance/suppliers/S1')).toHaveLength(1));
  });

  it('is read-only without the update permission', async () => {
    mockApi({ ...financeBase, 'GET /v1/finance/customers/C1': party() });
    renderApp(<PartyFormPage party="customers" id="C1" />);
    expect(await screen.findByLabelText(/Raison sociale/)).toBeDisabled();
    expect(screen.queryByRole('button', { name: 'Enregistrer' })).not.toBeInTheDocument();
  });
});
