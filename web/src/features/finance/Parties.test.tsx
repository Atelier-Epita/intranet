import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { chooseOption } from '../../test/fields';
import { financeBase, party } from '../../test/financeFixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { PartiesPage } from './PartiesPage';

vi.setConfig({ testTimeout: 90_000 });

afterEach(() => {
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

const box = (scope: HTMLElement, name: string | RegExp) =>
  within(scope).getByRole('textbox', { name });

describe('PartiesPage', () => {
  it('lists customers, searches and filters by kind', async () => {
    const user = userEvent.setup();
    const api = mockApi({ ...financeBase, 'GET /v1/finance/customers': page([party()], 'n') });
    renderWithRouter(<PartiesPage party="customers" />, {
      permissions: [Permissions.customerCreate],
    });
    expect(await screen.findByRole('rowheader', { name: 'EPITA' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Nouveau client' })).toBeInTheDocument();
    await user.type(screen.getByRole('searchbox', { name: 'Rechercher' }), 'epi');
    await chooseOption(user, 'Type', 'Administration');
    await waitFor(() =>
      expect(
        api.calls.some((c) => c.query.get('q') === 'epi' && c.query.get('kind') === 'public_body'),
      ).toBe(true),
    );
  });

  it('hides creation without permission and shows an empty state', async () => {
    mockApi({ ...financeBase, 'GET /v1/finance/suppliers': page([]) });
    renderWithRouter(<PartiesPage party="suppliers" />);
    expect(await screen.findByText('Aucun résultat.')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Nouveau fournisseur' })).not.toBeInTheDocument();
  });

  it('validates then creates a customer linked to a member', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/customers': page([]),
      'POST /v1/finance/customers': party(),
      'GET /v1/members/directory': page([{ id: 'kc-9', display_name: 'Grace Hopper' }]),
    });
    const { router } = renderWithRouter(<PartiesPage party="customers" />, {
      url: '/app/finance/customers?modal=party&id=new',
      permissions: [Permissions.customerCreate],
    });
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau client' });
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(box(dialog, /Raison sociale/), 'EPITA');
    await user.type(box(dialog, 'SIRET'), '123');
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(within(dialog).getByText('Le SIRET compte 14 chiffres.')).toBeInTheDocument();
    await user.clear(box(dialog, 'SIRET'));
    await user.type(
      within(dialog).getByRole('combobox', { name: 'Lien avec un membre (facultatif)' }),
      'gra',
    );
    await user.click(await screen.findByRole('option', { name: /Grace Hopper/ }));
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('POST /v1/finance/customers')).toHaveLength(1));
    expect(api.find('POST /v1/finance/customers')[0]?.body).toMatchObject({
      name: 'EPITA',
      user_id: 'kc-9',
      kind: 'company',
    });
    await waitFor(() => expect(currentSearch(router)).not.toContain('modal'));
  });

  it('edits and deletes a supplier, showing server errors', async () => {
    const user = userEvent.setup();
    let fail = true;
    const leroy = party({ id: 'S1', name: 'Leroy', kind: 'individual', siret: undefined });
    const api = mockApi({
      ...financeBase,
      'GET /v1/finance/suppliers': page([leroy]),
      'GET /v1/finance/suppliers/S1': leroy,
      'PUT /v1/finance/suppliers/S1': () =>
        fail ? problem(422, 'validation_failed', { fields: { name: 'max' } }) : leroy,
      'DELETE /v1/finance/suppliers/S1': noContent(),
    });
    renderWithRouter(<PartiesPage party="suppliers" />, {
      url: '/app/finance/suppliers',
      permissions: [Permissions.supplierUpdate, Permissions.supplierDelete],
    });
    await user.click(await screen.findByRole('rowheader', { name: 'Leroy' }));
    const dialog = await screen.findByRole('dialog', { name: /Leroy/ });
    expect(within(dialog).queryByRole('textbox', { name: 'SIRET' })).not.toBeInTheDocument();
    expect(
      within(dialog).queryByRole('combobox', { name: 'Lien avec un membre (facultatif)' }),
    ).not.toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    expect(await within(dialog).findByText('Valeur trop longue.')).toBeInTheDocument();
    fail = false;
    await user.click(within(dialog).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PUT /v1/finance/suppliers/S1')).toHaveLength(2));
    await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());

    await user.click(screen.getByRole('button', { name: 'Actions' }));
    await user.click(await screen.findByRole('menuitem', { name: 'Supprimer' }));
    const confirm = await screen.findByRole('dialog', { name: /Supprimer « Leroy »/ });
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer' }));
    await waitFor(() => expect(api.find('DELETE /v1/finance/suppliers/S1')).toHaveLength(1));
  });

  it('shows read-only details without the update permission', async () => {
    mockApi({
      ...financeBase,
      'GET /v1/finance/customers': page([party()]),
      'GET /v1/finance/customers/C1': party({ address: { city: 'Paris' } }),
    });
    renderWithRouter(<PartiesPage party="customers" />, {
      url: '/app/finance/customers?modal=party&id=C1',
    });
    const dialog = await screen.findByRole('dialog', { name: /EPITA/ });
    expect(await within(dialog).findByText('Paris')).toBeInTheDocument();
    expect(within(dialog).queryByRole('button', { name: 'Enregistrer' })).not.toBeInTheDocument();
  });
});
