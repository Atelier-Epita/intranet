import { configure, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Grant } from '../../api/authzTypes';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, problem, renderApp } from '../../test/app';
import { catalog, role, sites } from '../../test/fixtures';
import { routerMock } from '../../test/routerMock';
import { RoleDetailPage } from './RoleDetailPage';

vi.mock('@tanstack/react-router', async () =>
  (await import('../../test/routerMock')).mockRouterModule(),
);

configure({ asyncUtilTimeout: 4000 });

afterEach(() => {
  vi.unstubAllGlobals();
  routerMock.navigate.mockClear();
});

const ALL = [
  Permissions.rolesRead,
  Permissions.rolesUpdate,
  Permissions.rolesDelete,
  Permissions.rolesAssign,
];

function routes(extra: Record<string, unknown> = {}) {
  return mockApi({
    'GET /v1/authz/roles/r1': role(),
    'GET /v1/authz/permissions': page(catalog),
    'GET /v1/authz/settings/sites': page(sites),
    'GET /v1/authz/roles/r1/assignments': page([]),
    ...extra,
  });
}

describe('RoleDetailPage', () => {
  it('updates name, description and Keycloak mapping', async () => {
    const user = userEvent.setup();
    let current = role();
    const api = routes({
      'GET /v1/authz/roles/r1': () => current,
      'PATCH /v1/authz/roles/r1': () => {
        current = role({ name: 'Coord', version: 2 });
        return current;
      },
    });
    renderApp(<RoleDetailPage roleId="r1" />, { permissions: ALL });
    const name = await screen.findByLabelText(/^Nom/);
    await user.clear(name);
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await user.type(name, 'Coord');
    await user.type(screen.getByLabelText(/Rôle Keycloak/), 'coord');
    await user.click(screen.getByRole('button', { name: 'Enregistrer' }));
    await vi.waitFor(() =>
      expect(api.find('PATCH /v1/authz/roles/r1')[0]?.body).toEqual({
        name: 'Coord',
        description: 'Coordination',
        keycloak_role: 'coord',
      }),
    );
    expect(await screen.findByRole('heading', { name: 'Coord' })).toBeInTheDocument();
  });

  it('edits grants by service and scope, then saves them', async () => {
    const user = userEvent.setup();
    let saved: Grant[] = [];
    const api = routes({
      'PUT /v1/authz/roles/r1/grants': ({ body }: { body: unknown }) => {
        saved = (body as { grants: Grant[] }).grants;
        return saved.length === 3
          ? problem(422, 'validation_failed', {
              fields: { 'grants.2.resource': 'invalid_pattern' },
            })
          : role({ grants: saved, version: 2 });
      },
    });
    renderApp(<RoleDetailPage roleId="r1" />, { permissions: ALL });
    expect(await screen.findByText(/Toute l'organisation/, { selector: 'li' })).toBeInTheDocument();
    const perm = await screen.findByLabelText('Permission');
    const level = screen.getByLabelText('Portée');
    const add = screen.getByRole('button', { name: 'Ajouter' });

    await user.click(add);
    expect(screen.getByRole('alert')).toHaveTextContent('Ce champ est obligatoire.');

    await user.selectOptions(perm, 'inventory.item.read');
    await user.selectOptions(level, 'site');
    await user.click(add);
    expect(screen.getByRole('alert')).toHaveTextContent('Identifiant de site invalide');
    await user.selectOptions(screen.getByLabelText('Site'), 'lyon');
    expect(screen.getByText('atl:inventory:lyon:item/*')).toBeInTheDocument();
    await user.click(add);
    expect(screen.getByText(/site lyon/)).toBeInTheDocument();

    await user.selectOptions(perm, 'authz.apikey.read');
    await user.selectOptions(level, 'resource');
    await user.type(screen.getByLabelText('Identifiant de la ressource'), 'k1');
    await user.click(add);
    expect(screen.getByText(/ressource k1/)).toBeInTheDocument();
    expect(screen.getByText('Mode admin')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Enregistrer les permissions' }));
    expect(
      await screen.findByText('Ressource invalide pour cette permission.'),
    ).toBeInTheDocument();
    expect(saved).toHaveLength(3);

    await user.click(screen.getByRole('button', { name: /authz\.apikey\.read/ }));
    await user.click(screen.getByRole('button', { name: /members\.member\.read/ }));
    await user.click(screen.getByRole('button', { name: 'Enregistrer les permissions' }));
    await vi.waitFor(() => expect(api.find('PUT /v1/authz/roles/r1/grants')).toHaveLength(2));
    expect(saved).toEqual([
      { permission: 'inventory.item.read', resource: 'atl:inventory:lyon:item/*' },
    ]);
  });

  it('discards grant changes', async () => {
    const user = userEvent.setup();
    routes();
    renderApp(<RoleDetailPage roleId="r1" />, { permissions: ALL });
    await user.click(await screen.findByRole('button', { name: /members\.member\.read/ }));
    expect(screen.getByText('Aucune permission.')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Annuler les changements' }));
    expect(screen.queryByText('Aucune permission.')).not.toBeInTheDocument();
  });

  it('deletes a role after a strong confirmation', async () => {
    const user = userEvent.setup();
    const api = routes({ 'DELETE /v1/authz/roles/r1': noContent() });
    renderApp(<RoleDetailPage roleId="r1" />, { permissions: ALL });
    await user.click(await screen.findByRole('button', { name: 'Supprimer le rôle' }));
    const confirm = screen.getByRole('button', { name: 'Confirmer : Supprimer le rôle' });
    expect(confirm).toBeDisabled();
    await user.type(screen.getByLabelText(/Pour confirmer/), 'Coordinateur');
    await user.click(confirm);
    await vi.waitFor(() =>
      expect(routerMock.navigate).toHaveBeenCalledWith({ to: '/app/administration/roles' }),
    );
    expect(api.find('DELETE /v1/authz/roles/r1')).toHaveLength(1);
  });

  it('is read-only without update permission and never deletes system roles', async () => {
    routes({ 'GET /v1/authz/roles/r1': role({ system: true }) });
    renderApp(<RoleDetailPage roleId="r1" />, {
      permissions: [Permissions.rolesRead, Permissions.rolesDelete],
    });
    const heading = await screen.findByRole('heading', { name: /Coordinateur/ });
    expect(within(heading).getByText('Système')).toBeInTheDocument();
    expect(screen.getByLabelText(/^Nom/)).toBeDisabled();
    expect(screen.queryByRole('button', { name: 'Enregistrer' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Ajouter' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Supprimer le rôle' })).not.toBeInTheDocument();
    expect(await screen.findByText("Personne n'a ce rôle.")).toBeInTheDocument();
  });
});
