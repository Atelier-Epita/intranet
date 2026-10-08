import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, noContent, page } from '../test/app';
import * as access from './projectAccess';
import * as api from './projects';

afterEach(() => {
  vi.unstubAllGlobals();
});

const B = '/v1/projects';
const P = { id: 'p1', site_id: 'paris' };

describe('projects api', () => {
  it('lists projects with filters and builds ARNs', async () => {
    const m = mockApi({ [`GET ${B}`]: page([]) });
    await api.listProjects({ status: 'quoted', mine: false, q: 'rob', limit: 10, cursor: 'c' });
    expect(Object.fromEntries(m.calls[0]?.query ?? [])).toEqual({
      status: 'quoted',
      q: 'rob',
      limit: '10',
      cursor: 'c',
    });
    expect(api.projectArn(P)).toBe('atl:projects:paris:project/p1');
    expect(api.projectGrantResource(P)).toBe('atl:projects:paris:project/p1/*');
  });

  it('sends project writes and sub-resource calls', async () => {
    const m = mockApi({
      [`GET ${B}/p1`]: { id: 'p1' },
      [`POST ${B}`]: { id: 'p1' },
      [`PATCH ${B}/p1`]: { id: 'p1' },
      [`DELETE ${B}/p1`]: noContent(),
      [`POST ${B}/p1/status`]: { id: 'p1' },
      [`POST ${B}/p1/provision`]: { id: 'p1' },
      [`GET ${B}/p1/needs`]: page([]),
      [`POST ${B}/p1/needs`]: { id: 'n1' },
      [`PATCH ${B}/p1/needs/n1`]: { id: 'n1' },
      [`DELETE ${B}/p1/needs/n1`]: noContent(),
      [`GET ${B}/p1/costs`]: { total_cents: 0 },
    });
    await api.getProject('p1');
    await api.createProject({ name: 'A', site_id: 'paris' });
    await api.updateProject('p1', { name: 'B' });
    await api.deleteProject('p1');
    await api.changeProjectStatus('p1', 'quoted');
    await api.provisionProject('p1');
    await api.needsApi.list('p1', { status: 'requested', limit: 5 });
    await api.needsApi.list('p1');
    await api.needsApi.create('p1', { kind: 'tool', description: 'x', quantity: 1 });
    await api.needsApi.update('p1', 'n1', { kind: 'tool', description: 'y', quantity: 2 });
    await api.needsApi.remove('p1', 'n1');
    await api.projectCosts('p1');
    expect(m.calls.map((c) => `${c.method} ${c.path}`)).toEqual([
      `GET ${B}/p1`,
      `POST ${B}`,
      `PATCH ${B}/p1`,
      `DELETE ${B}/p1`,
      `POST ${B}/p1/status`,
      `POST ${B}/p1/provision`,
      `GET ${B}/p1/needs`,
      `GET ${B}/p1/needs`,
      `POST ${B}/p1/needs`,
      `PATCH ${B}/p1/needs/n1`,
      `DELETE ${B}/p1/needs/n1`,
      `GET ${B}/p1/costs`,
    ]);
    expect(m.calls[4]?.body).toEqual({ status: 'quoted' });
    expect(m.calls[6]?.query.get('status')).toBe('requested');
  });

  it('calls the authz project endpoints with the site', async () => {
    const A = '/v1/authz/projects/p1';
    const m = mockApi({
      [`GET ${A}/roles`]: page([]),
      [`POST ${A}/roles`]: { id: 'r1' },
      [`PATCH ${A}/roles/r1`]: { id: 'r1' },
      [`DELETE ${A}/roles/r1`]: noContent(),
      [`PUT ${A}/roles/r1/grants`]: { id: 'r1' },
      [`GET ${A}/roles/r1/assignments`]: page([]),
      [`POST ${A}/roles/r1/assignments`]: { items: [] },
      [`POST ${A}/roles/r1/assignments/remove`]: { removed: 1 },
      [`GET ${A}/api-keys`]: page([]),
      [`POST ${A}/api-keys`]: { id: 'k1', key: 's' },
      [`POST ${A}/api-keys/k1/rotate`]: { id: 'k1', key: 's2' },
      [`DELETE ${A}/api-keys/k1`]: noContent(),
    });
    const sub = [{ kind: 'user' as const, id: 'u1' }];
    await access.listProjectRoles(P, { limit: 5 });
    await access.createProjectRole(P, { name: 'R' });
    await access.updateProjectRole(P, 'r1', { name: 'S' });
    await access.deleteProjectRole(P, 'r1');
    await access.replaceProjectRoleGrants(P, 'r1', []);
    await access.listProjectRoleAssignments(P, 'r1');
    await access.assignProjectRole(P, 'r1', sub);
    await access.unassignProjectRole(P, 'r1', sub);
    await access.listProjectApiKeys(P);
    await access.createProjectApiKey(P, { name: 'CI' });
    await access.rotateProjectApiKey(P, 'k1');
    await access.revokeProjectApiKey(P, 'k1');
    expect(m.calls).toHaveLength(12);
    expect(m.calls.every((c) => c.query.get('site') === 'paris')).toBe(true);
    expect(m.calls[6]?.body).toEqual({ subjects: sub });
  });
});
