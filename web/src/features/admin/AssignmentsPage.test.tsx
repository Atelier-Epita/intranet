import { configure, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Assignment } from '../../api/authzTypes';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { member, role } from '../../test/fixtures';
import { AssignmentsPage } from './AssignmentsPage';
import { RoleAssignments } from './RoleAssignments';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

configure({ asyncUtilTimeout: 3000 });
afterEach(() => vi.unstubAllGlobals());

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

const ADMIN = [Permissions.rolesRead, Permissions.rolesAssign, Permissions.membersRead];

describe('AssignmentsPage', () => {
  it('loads the assignments of the chosen role', async () => {
    const user = userEvent.setup();
    mockApi({
      'GET /v1/authz/roles': page([role(), role({ id: 'r2', name: 'Bureau' })]),
      'GET /v1/authz/roles/r2/assignments': page([]),
    });
    renderApp(<AssignmentsPage />, { permissions: [Permissions.rolesRead] });
    await user.selectOptions(await screen.findByLabelText('Rôle'), 'r2');
    expect(await screen.findByText("Personne n'a ce rôle.")).toBeInTheDocument();
    expect(screen.queryByText('Attribuer le rôle')).not.toBeInTheDocument();
  });
});

describe('RoleAssignments', () => {
  it('shows holders and unassigns manual ones in bulk', async () => {
    const user = userEvent.setup();
    const api = mockApi({
      'GET /v1/authz/roles/r1/assignments': page(assignments, 'next'),
      'GET /v1/members/m1': member(),
      'POST /v1/authz/roles/r1/assignments/remove': { removed: 1 },
    });
    renderApp(<RoleAssignments roleId="r1" />, { permissions: ADMIN });
    const box = await screen.findByRole('checkbox', { name: /Grace Hopper/ });
    expect(screen.getByText('k1')).toBeInTheDocument();
    expect(screen.getByText('Via Keycloak')).toBeInTheDocument();
    expect(screen.getAllByRole('checkbox')).toHaveLength(1);
    await user.click(box);
    await user.click(screen.getByRole('button', { name: 'Retirer à 1 titulaire' }));
    await vi.waitFor(() =>
      expect(api.find('POST /v1/authz/roles/r1/assignments/remove')[0]?.body).toEqual({
        subjects: [{ kind: 'user', id: 'm1' }],
      }),
    );
    await user.click(screen.getByRole('button', { name: 'Page suivante' }));
    await vi.waitFor(() =>
      expect(api.find('GET /v1/authz/roles/r1/assignments').at(-1)?.query.get('cursor')).toBe(
        'next',
      ),
    );
  });

  it('searches members and assigns the role', async () => {
    const user = userEvent.setup();
    let fail = true;
    const api = mockApi({
      'GET /v1/authz/roles/r1/assignments': page([]),
      'GET /v1/members': page([
        member({ id: 'm2', display_name: 'Grace Two' }),
        member({ id: 'm3', display_name: '', first_name: 'Alan', last_name: 'Turing' }),
      ]),
      'POST /v1/authz/roles/r1/assignments': () => {
        if (fail) {
          fail = false;
          return problem(403, 'forbidden');
        }
        return { items: [] };
      },
    });
    renderApp(<RoleAssignments roleId="r1" />, { permissions: ADMIN });
    await user.type(await screen.findByRole('searchbox', { name: 'Rechercher des membres' }), 'gr');
    const two = await screen.findByRole('checkbox', { name: /Grace Two/ });
    expect(screen.getByRole('checkbox', { name: /Alan Turing/ })).toBeInTheDocument();
    expect(api.find('GET /v1/members')[0]?.query.get('q')).toBe('gr');
    expect(api.find('GET /v1/members')[0]?.query.get('limit')).toBe('10');
    await user.click(two);
    await user.click(screen.getByRole('checkbox', { name: /Alan Turing/ }));
    await user.click(screen.getByRole('checkbox', { name: /Alan Turing/ }));
    const assign = screen.getByRole('button', { name: 'Attribuer à 1 membre' });
    await user.click(assign);
    expect(
      await screen.findByText("Vous n'avez pas la permission d'effectuer cette action."),
    ).toBeInTheDocument();
    await user.click(assign);
    await vi.waitFor(() =>
      expect(api.find('POST /v1/authz/roles/r1/assignments')[1]?.body).toEqual({
        subjects: [{ kind: 'user', id: 'm2' }],
      }),
    );
    expect(await screen.findByRole('button', { name: 'Attribuer à 0 membre' })).toBeDisabled();
  });

  it('shows raw subject IDs without member access', async () => {
    mockApi({ 'GET /v1/authz/roles/r1/assignments': page([assignments[0]]) });
    renderApp(<RoleAssignments roleId="r1" />, { permissions: [Permissions.rolesRead] });
    expect(await screen.findByText('m1')).toBeInTheDocument();
    expect(screen.queryByRole('checkbox')).not.toBeInTheDocument();
  });
});
