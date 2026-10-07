import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permissions } from '../../lib/permissions';
import { mockApi, page, problem, renderApp } from '../../test/app';
import { role } from '../../test/fixtures';
import { routerMock } from '../../test/routerMock';
import { validateRole } from './RoleFields';
import { RolesPage } from './RolesPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

afterEach(() => {
  vi.unstubAllGlobals();
  routerMock.navigate.mockClear();
});

const roles = [
  role(),
  role({
    id: 'r2',
    name: 'Bureau',
    system: true,
    keycloak_role: 'bureau',
    grants: [],
    description: '',
  }),
];

describe('validateRole', () => {
  it('mirrors the server limits', () => {
    expect(validateRole({ name: ' ' })).toEqual({ name: 'required' });
    expect(
      validateRole({
        name: 'x'.repeat(101),
        description: 'd'.repeat(1001),
        keycloak_role: 'k'.repeat(101),
      }),
    ).toEqual({ name: 'max', description: 'max', keycloak_role: 'max' });
    expect(validateRole({ name: 'ok' })).toEqual({});
  });
});

describe('RolesPage', () => {
  it('lists global roles with their mapping and grant count', async () => {
    const api = mockApi({ 'GET /v1/authz/roles': page(roles) });
    renderApp(<RolesPage />, { permissions: [Permissions.rolesRead] });
    expect(await screen.findByRole('link', { name: 'Coordinateur' })).toBeInTheDocument();
    expect(screen.getByText('Système')).toBeInTheDocument();
    expect(screen.getByText('bureau')).toBeInTheDocument();
    expect(api.calls[0]?.query.get('scope')).toBe('global');
    expect(screen.queryByRole('button', { name: 'Nouveau rôle' })).not.toBeInTheDocument();
  });

  it('creates a role, showing client and server field errors', async () => {
    const user = userEvent.setup();
    let attempts = 0;
    const api = mockApi({
      'GET /v1/authz/roles': page(roles),
      'POST /v1/authz/roles': () =>
        ++attempts === 1
          ? problem(422, 'validation_failed', { fields: { name: 'max' } })
          : role({ id: 'r9', name: 'Lab' }),
    });
    renderApp(<RolesPage />, { permissions: [Permissions.rolesRead, Permissions.rolesCreate] });
    await user.click(screen.getByRole('button', { name: 'Nouveau rôle' }));
    await user.click(screen.getByRole('button', { name: 'Créer le rôle' }));
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    expect(api.find('POST /v1/authz/roles')).toHaveLength(0);

    await user.type(screen.getByLabelText(/^Nom/), ' Lab ');
    await user.type(screen.getByLabelText(/Rôle Keycloak/), 'lab');
    await user.click(screen.getByRole('button', { name: 'Créer le rôle' }));
    expect(await screen.findByText('Valeur trop longue.')).toBeInTheDocument();
    expect(api.find('POST /v1/authz/roles')[0]?.body).toEqual({
      name: 'Lab',
      keycloak_role: 'lab',
    });

    await user.click(screen.getByRole('button', { name: 'Créer le rôle' }));
    await vi.waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({
        to: '/app/administration/roles/$roleId',
        params: { roleId: 'r9' },
      }),
    );
  });

  it('cancels the creation form', async () => {
    const user = userEvent.setup();
    mockApi({ 'GET /v1/authz/roles': page([]) });
    renderApp(<RolesPage />, { permissions: [Permissions.rolesCreate] });
    await user.click(screen.getByRole('button', { name: 'Nouveau rôle' }));
    await user.click(screen.getByRole('button', { name: 'Annuler' }));
    expect(screen.queryByRole('button', { name: 'Créer le rôle' })).not.toBeInTheDocument();
  });
});
