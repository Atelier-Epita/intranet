import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Assignment } from '../../api/authzTypes';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem } from '../../test/app';
import { catalog, member, role, sites } from '../../test/fixtures';
import { currentSearch, renderWithRouter } from '../../test/router';
import { AssignmentsPage } from './AssignmentsPage';
import { validateRole } from './RoleFormModal';
import { RolesPage } from './RolesPage';

afterEach(() => vi.unstubAllGlobals());

const ADMIN = [
  Permissions.rolesRead,
  Permissions.rolesCreate,
  Permissions.rolesUpdate,
  Permissions.rolesDelete,
  Permissions.rolesAssign,
  Permissions.membersRead,
];

const assignments: Assignment[] = [
  {
    id: 'a1',
    role_id: 'r1',
    subject_kind: 'user',
    subject_id: 'm1',
    source: 'manual',
    active: true,
  },
  {
    id: 'a2',
    role_id: 'r1',
    subject_kind: 'api_key',
    subject_id: 'k1',
    source: 'keycloak',
    active: true,
  },
];

const base = {
  'GET /v1/authz/roles': page([
    role({ keycloak_role: 'kc-coord' }),
    role({ id: 'r2', name: 'Bureau', system: true, grants: [] }),
  ]),
  'GET /v1/authz/roles/r1': role({ keycloak_role: 'kc-coord' }),
  'GET /v1/authz/permissions': page(catalog),
  'GET /v1/authz/settings/sites': page(sites),
};

function renderRoles(url = '/app/admin/roles', permissions = ADMIN) {
  return renderWithRouter(<RolesPage />, { url, permissions });
}

describe('validateRole', () => {
  it('mirrors the server limits', () => {
    expect(validateRole({ name: ' ' })).toEqual({ name: 'required' });
    expect(
      validateRole({
        name: 'n'.repeat(101),
        description: 'd'.repeat(1001),
        keycloak_role: 'k'.repeat(101),
      }),
    ).toEqual({ name: 'max', description: 'max', keycloak_role: 'max' });
  });
});

describe('RolesPage', () => {
  it('lists global roles and opens the slide-out', async () => {
    const user = userEvent.setup();
    mockApi(base);
    const { router } = renderRoles();
    const table = await screen.findByRole('grid', { name: 'Rôles' });
    expect(await within(table).findByText('Coordinateur')).toBeInTheDocument();
    expect(within(table).getByText('kc-coord')).toBeInTheDocument();
    expect(within(table).getByText('Système')).toBeInTheDocument();
    await user.click(within(table).getByText('Coordinateur'));
    const panel = await screen.findByRole('dialog', { name: 'Coordinateur' });
    expect(currentSearch(router)).toBe('?panel=role&id=r1');
    expect(within(panel).getByText('Coordination')).toBeInTheDocument();
  });

  it('creates a role then opens its grants, with field errors', async () => {
    const user = userEvent.setup();
    let fail = true;
    const api = mockApi({
      ...base,
      'POST /v1/authz/roles': () =>
        fail ? problem(409, 'role_name_taken', { fields: { name: 'unique' } }) : role(),
    });
    const { router } = renderRoles();
    await user.click(await screen.findByRole('button', { name: 'Nouveau rôle' }));
    const dialog = await screen.findByRole('dialog', { name: 'Nouveau rôle' });
    await user.click(within(dialog).getByRole('button', { name: 'Créer le rôle' }));
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(within(dialog).getByRole('textbox', { name: 'Nom' }), 'Coordinateur');
    await user.click(within(dialog).getByRole('button', { name: 'Créer le rôle' }));
    expect(await within(dialog).findByText('Valeurs en double.')).toBeInTheDocument();
    fail = false;
    await user.click(within(dialog).getByRole('button', { name: 'Créer le rôle' }));
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=role&id=r1&tab=grants'));
    expect(api.find('POST /v1/authz/roles')[1]?.body).toEqual({ name: 'Coordinateur' });
  });

  it('edits the role from the slide-out and deletes it after typing its name', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      'PATCH /v1/authz/roles/r1': role({ name: 'Coordination' }),
      'DELETE /v1/authz/roles/r1': () => noContent(),
    });
    const { router } = renderRoles('/app/admin/roles?panel=role&id=r1');
    const panel = await screen.findByRole('dialog', { name: 'Coordinateur' });
    await user.click(within(panel).getByRole('button', { name: 'Modifier' }));
    const form = await screen.findByRole('dialog', { name: 'Modifier le rôle' });
    expect(currentSearch(router)).toContain('modal=role-edit&item=r1');
    const kc = await within(form).findByRole('textbox', { name: 'Rôle Keycloak associé' });
    await user.clear(kc);
    await user.click(within(form).getByRole('button', { name: 'Enregistrer' }));
    await waitFor(() => expect(api.find('PATCH /v1/authz/roles/r1')).toHaveLength(1));
    expect(api.find('PATCH /v1/authz/roles/r1')[0]?.body).toEqual({
      name: 'Coordinateur',
      description: 'Coordination',
      keycloak_role: '',
    });
    await waitFor(() => expect(currentSearch(router)).toBe('?panel=role&id=r1'));

    await user.click(within(panel).getByRole('button', { name: 'Supprimer le rôle' }));
    const confirm = await screen.findByRole('dialog', { name: 'Supprimer le rôle' });
    await user.type(within(confirm).getByRole('textbox'), 'Coordinateur');
    await user.click(within(confirm).getByRole('button', { name: 'Supprimer le rôle' }));
    await waitFor(() => expect(api.find('DELETE /v1/authz/roles/r1')).toHaveLength(1));
    await waitFor(() => expect(currentSearch(router)).toBe(''));
  });

  it('is read-only without update rights; system roles cannot be deleted', async () => {
    mockApi({ ...base, 'GET /v1/authz/roles/r1': role({ system: true }) });
    renderRoles('/app/admin/roles?panel=role&id=r1&tab=grants', [Permissions.rolesRead]);
    const panel = await screen.findByRole('dialog', { name: 'Coordinateur' });
    expect(await within(panel).findByText('members.member.read')).toBeInTheDocument();
    expect(within(panel).queryByRole('button', { name: 'Ajouter une permission' })).toBeNull();
    expect(within(panel).queryByRole('button', { name: 'Enregistrer les permissions' })).toBeNull();
  });
});

describe('role grants', () => {
  it('adds a site grant in a modal, removes one, resets and saves', async () => {
    const user = userEvent.setup();
    let fail = true;
    const api = mockApi({
      ...base,
      'PUT /v1/authz/roles/r1/grants': (c: { body: { grants: unknown[] } }) =>
        fail
          ? problem(422, 'validation_failed', { fields: { 'grants.0': 'unknown_permission' } })
          : role({ grants: c.body.grants as never, version: 2 }),
    });
    renderRoles('/app/admin/roles?panel=role&id=r1&tab=grants');
    const panel = await screen.findByRole('dialog', { name: 'Coordinateur' });
    await within(panel).findByText('members.member.read');
    const save = within(panel).getByRole('button', { name: 'Enregistrer les permissions' });
    expect(save).toBeDisabled();

    await user.click(within(panel).getByRole('button', { name: 'Ajouter une permission' }));
    const add = await screen.findByRole('dialog', { name: 'Ajouter une permission' });
    await user.click(within(add).getByRole('button', { name: 'Ajouter' }));
    expect(within(add).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.click(within(add).getByRole('button', { name: /Permission/ }));
    await user.click(await screen.findByRole('option', { name: /inventory.item.read/ }));
    await user.click(within(add).getByRole('button', { name: /Portée/ }));
    await user.click(await screen.findByRole('option', { name: 'Un site' }));
    await user.click(within(add).getByRole('button', { name: 'Ajouter' }));
    expect(within(add).getByText(/Identifiant de site invalide/)).toBeInTheDocument();
    await user.click(within(add).getByRole('button', { name: /^Choisir…\s*Site/ }));
    await user.click(await screen.findByRole('option', { name: 'Lyon' }));
    expect(within(add).getByText('atl:inventory:lyon:item/*')).toBeInTheDocument();
    await user.click(within(add).getByRole('button', { name: 'Ajouter' }));
    expect(await within(panel).findByText('inventory.item.read')).toBeInTheDocument();
    expect(within(panel).getByText('site Lyon')).toBeInTheDocument();

    await user.click(within(panel).getByRole('button', { name: 'Annuler les changements' }));
    expect(within(panel).queryByText('inventory.item.read')).toBeNull();
    await user.click(within(panel).getByRole('button', { name: 'Retirer members.member.read' }));
    expect(within(panel).getByText('Aucune permission.')).toBeInTheDocument();
    await user.click(save);
    await waitFor(() => expect(api.find('PUT /v1/authz/roles/r1/grants')).toHaveLength(1));
    fail = false;
    await user.click(save);
    await waitFor(() => expect(api.find('PUT /v1/authz/roles/r1/grants')).toHaveLength(2));
    expect(api.find('PUT /v1/authz/roles/r1/grants')[1]?.body).toEqual({ grants: [] });
  });
});

describe('role assignments', () => {
  it('assigns members picked by search and unassigns manual holders in bulk', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      ...base,
      'GET /v1/authz/roles/r1/assignments': page(assignments),
      'GET /v1/members/m1': member(),
      'GET /v1/members': page([member({ id: 'm2', display_name: 'Alan Turing' })]),
      'POST /v1/authz/roles/r1/assignments': { items: [] },
      'POST /v1/authz/roles/r1/assignments/remove': { removed: 1 },
    });
    renderRoles('/app/admin/roles?panel=role&id=r1&tab=assignments');
    const panel = await screen.findByRole('dialog', { name: 'Coordinateur' });
    expect(await within(panel).findByText('Grace Hopper')).toBeInTheDocument();
    expect(within(panel).getByText('k1')).toBeInTheDocument();
    expect(within(panel).getByText('Via Keycloak')).toBeInTheDocument();

    await user.click(within(panel).getAllByRole('checkbox')[0] as HTMLElement);
    const bar = within(panel).getByRole('region', { name: '1 élément sélectionné' });
    await user.click(within(bar).getByRole('button', { name: 'Retirer à 1 titulaire' }));
    const confirm = await screen.findByRole('dialog', { name: 'Retirer à 1 titulaire' });
    await user.click(within(confirm).getByRole('button', { name: 'Retirer à 1 titulaire' }));
    await waitFor(() =>
      expect(api.find('POST /v1/authz/roles/r1/assignments/remove')).toHaveLength(1),
    );
    expect(api.find('POST /v1/authz/roles/r1/assignments/remove')[0]?.body).toEqual({
      subjects: [{ kind: 'user', id: 'm1' }],
    });

    await user.click(within(panel).getByRole('button', { name: 'Attribuer le rôle' }));
    const dialog = await screen.findByRole('dialog', { name: 'Attribuer le rôle' });
    await user.click(within(dialog).getByRole('button', { name: 'Attribuer à 0 membre' }));
    expect(within(dialog).getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(within(dialog).getByRole('combobox'), 'ala');
    await user.click(await screen.findByRole('option', { name: /Alan Turing/ }));
    expect(within(dialog).getByRole('button', { name: 'Retirer Alan Turing' })).toBeInTheDocument();
    await user.click(within(dialog).getByRole('button', { name: 'Attribuer à 1 membre' }));
    await waitFor(() => expect(api.find('POST /v1/authz/roles/r1/assignments')).toHaveLength(1));
    expect(api.find('POST /v1/authz/roles/r1/assignments')[0]?.body).toEqual({
      subjects: [{ kind: 'user', id: 'm2' }],
    });
  });

  it('assignments page loads the holders of the chosen role, read-only', async () => {
    const user = userEvent.setup();
    mockApi({ ...base, 'GET /v1/authz/roles/r2/assignments': page([]) });
    renderWithRouter(<AssignmentsPage />, {
      url: '/app/admin/assignments',
      permissions: [Permissions.rolesRead],
    });
    expect(await screen.findByText(/Choisissez un rôle/)).toBeInTheDocument();
    await user.click(await screen.findByRole('button', { name: /Rôle/ }));
    await user.click(await screen.findByRole('option', { name: 'Bureau' }));
    expect(await screen.findByText("Personne n'a ce rôle.")).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Attribuer le rôle' })).toBeNull();
  });
});
