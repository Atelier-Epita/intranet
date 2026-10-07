import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { CatalogPermission } from '../../api/authzTypes';
import { Permissions } from '../../lib/permissions';
import { mockApi, noContent, page, renderApp } from '../../test/app';
import { apiKey, member, role } from '../../test/fixtures';
import { PROJECT_ID, project } from '../../test/projectFixtures';
import { ApiKeysTab } from './ApiKeysTab';
import { MembersTab } from './MembersTab';
import { grantNames, projectGrants } from './ProjectPermissions';

afterEach(() => {
  vi.unstubAllGlobals();
});

const A = `/v1/authz/projects/${PROJECT_ID}`;
const RES = `atl:projects:paris:project/${PROJECT_ID}/*`;
const perms: CatalogPermission[] = [
  { name: 'projects.project.read', scope: 'project', elevated: false, sensitive: false },
  { name: 'projects.project.update', scope: 'project', elevated: false, sensitive: false },
  { name: 'events.event.create', scope: 'project', elevated: false, sensitive: false },
  { name: 'members.member.read', scope: 'global', elevated: false, sensitive: false },
];

describe('project grants', () => {
  it('maps permission names to project grants', () => {
    const grants = projectGrants({ id: PROJECT_ID, site_id: 'paris' }, ['a.b.c']);
    expect(grants).toEqual([{ permission: 'a.b.c', resource: RES }]);
    expect(grantNames([...grants, ...grants])).toEqual(['a.b.c']);
    expect(grantNames(undefined)).toEqual([]);
  });
});

describe('MembersTab', () => {
  it('creates roles, edits permissions and manages role members', async () => {
    const responsable = role({
      id: 'R1',
      name: 'Responsable',
      scope: 'project',
      project_id: PROJECT_ID,
      grants: [{ permission: 'projects.project.read', resource: RES }],
    });
    const api = mockApi({
      'GET /v1/authz/permissions': page(perms),
      [`GET ${A}/roles`]: page([responsable]),
      [`POST ${A}/roles`]: responsable,
      [`PUT ${A}/roles/R1/grants`]: responsable,
      [`DELETE ${A}/roles/R1`]: noContent(),
      [`GET ${A}/roles/R1/assignments`]: page([
        {
          id: 'a1',
          role_id: 'R1',
          subject_kind: 'user',
          subject_id: 'kc-9',
          source: 'manual',
          active: true,
        },
      ]),
      [`POST ${A}/roles/R1/assignments`]: { items: [] },
      [`POST ${A}/roles/R1/assignments/remove`]: { removed: 1 },
      'GET /v1/members': page([member({ id: 'kc-7', display_name: 'Ada Byron' })]),
      'GET /v1/members/kc-9': member({ id: 'kc-9', display_name: 'Grace Hopper' }),
    });
    renderApp(<MembersTab project={project()} />, { permissions: [Permissions.membersRead] });
    expect((await screen.findAllByText('Grace Hopper')).length).toBeGreaterThan(0);
    expect(screen.getByText('Vous')).toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Créer un rôle' }));
    await userEvent.click(
      screen.getAllByRole('button', { name: 'Créer un rôle' })[0] as HTMLElement,
    );
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await userEvent.type(screen.getByLabelText(/^Nom du rôle/), 'Peintres');
    const checks = await screen.findAllByRole('checkbox', { name: 'events.event.create' });
    await userEvent.click(checks[0] as HTMLElement);
    expect(screen.queryByRole('checkbox', { name: 'members.member.read' })).not.toBeInTheDocument();
    await userEvent.click(
      screen.getAllByRole('button', { name: 'Créer un rôle' })[0] as HTMLElement,
    );
    await waitFor(() => expect(api.find(`POST ${A}/roles`)).toHaveLength(1));
    expect(api.find(`POST ${A}/roles`)[0]?.body).toEqual({
      name: 'Peintres',
      grants: [{ permission: 'events.event.create', resource: RES }],
    });

    await userEvent.click(screen.getByText('Responsable', { selector: 'strong' }));
    const update = screen.getAllByRole('checkbox', { name: 'projects.project.update' });
    await userEvent.click(update.at(-1) as HTMLElement);
    await userEvent.click(screen.getByRole('button', { name: 'Enregistrer les permissions' }));
    await waitFor(() => expect(api.find(`PUT ${A}/roles/R1/grants`)).toHaveLength(1));
    expect(api.find(`PUT ${A}/roles/R1/grants`)[0]?.query.get('site')).toBe('paris');

    await userEvent.click(screen.getByRole('button', { name: 'Retirer' }));
    await waitFor(() => expect(api.find(`POST ${A}/roles/R1/assignments/remove`)).toHaveLength(1));
    await userEvent.type(screen.getByLabelText('Rechercher des membres'), 'ada');
    await userEvent.click(await screen.findByRole('checkbox', { name: /Ada Byron/ }));
    await userEvent.click(screen.getByRole('button', { name: /Attribuer à 1/ }));
    await waitFor(() => expect(api.find(`POST ${A}/roles/R1/assignments`)).toHaveLength(1));
    expect(api.find(`POST ${A}/roles/R1/assignments`)[0]?.body).toEqual({
      subjects: [{ kind: 'user', id: 'kc-7' }],
    });

    await userEvent.click(screen.getByRole('button', { name: 'Supprimer le rôle' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    await waitFor(() => expect(api.find(`DELETE ${A}/roles/R1`)).toHaveLength(1));
  });

  it('explains when members cannot be searched', async () => {
    mockApi({
      'GET /v1/authz/permissions': page(perms),
      [`GET ${A}/roles`]: page([role({ id: 'R2', name: 'Participant', scope: 'project' })]),
      [`GET ${A}/roles/R2/assignments`]: page([]),
    });
    renderApp(<MembersTab project={project({ member_ids: [] })} />);
    await userEvent.click(await screen.findByText('Participant', { selector: 'strong' }));
    expect(await screen.findByText(/annuaire non autorisé/)).toBeInTheDocument();
  });
});

describe('ApiKeysTab', () => {
  it('creates, rotates and revokes project keys', async () => {
    const created = {
      ...apiKey({ owner_kind: 'project', owner_id: PROJECT_ID }),
      key: 'atl_secret',
    };
    const api = mockApi({
      'GET /v1/authz/permissions': page(perms),
      [`GET ${A}/api-keys`]: page([apiKey({ owner_kind: 'project', owner_id: PROJECT_ID })]),
      [`POST ${A}/api-keys`]: created,
      [`POST ${A}/api-keys/k1/rotate`]: created,
      [`DELETE ${A}/api-keys/k1`]: noContent(),
    });
    renderApp(<ApiKeysTab project={project()} />);
    expect(await screen.findByText('CI')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: 'Nouvelle clé' }));
    await userEvent.click(screen.getByRole('button', { name: /Créer la clé/ }));
    expect(screen.getByText('Ce champ est obligatoire.')).toBeInTheDocument();
    await userEvent.type(screen.getByLabelText(/^Nom/), 'Imprimante');
    await userEvent.type(screen.getByLabelText(/Adresses IP/), 'nope');
    await userEvent.click(screen.getByRole('button', { name: /Créer la clé/ }));
    expect(screen.getByText(/Plage d'adresses invalide/)).toBeInTheDocument();
    await userEvent.clear(screen.getByLabelText(/Adresses IP/));
    await userEvent.click(await screen.findByRole('checkbox', { name: 'projects.project.read' }));
    await userEvent.click(screen.getByRole('button', { name: /Créer la clé/ }));
    expect(api.find(`POST ${A}/api-keys`)[0]?.body).toEqual({
      name: 'Imprimante',
      grants: [{ permission: 'projects.project.read', resource: RES }],
    });
    expect(await screen.findByText('Clé « CI » :')).toBeInTheDocument();
    await userEvent.click(screen.getByRole('button', { name: "J'ai copié la clé" }));
    await userEvent.click(screen.getByRole('button', { name: 'Renouveler' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    await waitFor(() => expect(api.find(`POST ${A}/api-keys/k1/rotate`)).toHaveLength(1));
    await userEvent.click(screen.getByRole('button', { name: 'Révoquer' }));
    await userEvent.click(screen.getByRole('button', { name: /Confirmer/ }));
    await waitFor(() => expect(api.find(`DELETE ${A}/api-keys/k1`)).toHaveLength(1));
  });
});
