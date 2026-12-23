import { expect, it } from 'vitest';
import { type EndpointCase, expectRequests } from '../test/endpoints';
import * as access from './projectAccess';
import * as api from './projects';

const B = '/v1/projects';
const P = { id: 'p1', site_id: 'paris' };

it('builds project ARNs', () => {
  expect(api.projectArn(P)).toBe('atl:projects:paris:project/p1');
  expect(api.projectGrantResource(P)).toBe('atl:projects:paris:project/p1/*');
});

it('calls the project endpoints', () => {
  const need = { kind: 'tool', description: 'x', quantity: 1 } as const;
  return expectRequests([
    [
      () => api.listProjects({ status: 'quoted', mine: false, q: 'rob', limit: 10, cursor: 'c' }),
      `GET ${B}`,
      undefined,
      { status: 'quoted', q: 'rob', limit: '10', cursor: 'c' },
    ],
    [() => api.getProject('p1'), `GET ${B}/p1`],
    [
      () => api.createProject({ name: 'A', site_id: 'paris' }),
      `POST ${B}`,
      { name: 'A', site_id: 'paris' },
    ],
    [() => api.updateProject('p1', { name: 'B' }), `PATCH ${B}/p1`, { name: 'B' }],
    [() => api.deleteProject('p1'), `DELETE ${B}/p1`],
    [() => api.changeProjectStatus('p1', 'quoted'), `POST ${B}/p1/status`, { status: 'quoted' }],
    [() => api.provisionProject('p1'), `POST ${B}/p1/provision`],
    [
      () => api.needsApi.list('p1', { status: 'requested', limit: 5 }),
      `GET ${B}/p1/needs`,
      undefined,
      { status: 'requested', limit: '5' },
    ],
    [() => api.needsApi.list('p1'), `GET ${B}/p1/needs`],
    [() => api.needsApi.create('p1', need), `POST ${B}/p1/needs`, need],
    [() => api.needsApi.update('p1', 'n1', need), `PATCH ${B}/p1/needs/n1`, need],
    [() => api.needsApi.remove('p1', 'n1'), `DELETE ${B}/p1/needs/n1`],
    [() => api.productsApi.list('p1'), `GET ${B}/p1/products`],
    [() => api.costEntriesApi.list('p1'), `GET ${B}/p1/costs/entries`],
    [() => api.projectCosts('p1'), `GET ${B}/p1/costs`],
  ]);
});

it('calls the preset endpoints', () => {
  const preset = { name: 'Vente' } as unknown as Parameters<typeof api.createProjectPreset>[0];
  return expectRequests([
    [() => api.listProjectPresets(), `GET ${B}/presets`],
    [() => api.getProjectPreset('s1'), `GET ${B}/presets/s1`],
    [() => api.createProjectPreset(preset), `POST ${B}/presets`, preset],
    [() => api.updateProjectPreset('s1', preset), `PUT ${B}/presets/s1`, preset],
    [() => api.deleteProjectPreset('s1'), `DELETE ${B}/presets/s1`],
  ]);
});

it('calls the authz project endpoints with the site', () => {
  const A = '/v1/authz/projects/p1';
  const subjects = [{ kind: 'user' as const, id: 'u1' }];
  const cases: EndpointCase[] = [
    [() => access.listProjectRoles(P), `GET ${A}/roles`],
    [() => access.createProjectRole(P, { name: 'R' }), `POST ${A}/roles`, { name: 'R' }],
    [() => access.deleteProjectRole(P, 'r1'), `DELETE ${A}/roles/r1`],
    [
      () => access.replaceProjectRoleGrants(P, 'r1', []),
      `PUT ${A}/roles/r1/grants`,
      { grants: [] },
    ],
    [() => access.listProjectRoleAssignments(P, 'r1'), `GET ${A}/roles/r1/assignments`],
    [
      () => access.assignProjectRole(P, 'r1', subjects),
      `POST ${A}/roles/r1/assignments`,
      { subjects },
    ],
    [
      () => access.unassignProjectRole(P, 'r1', subjects),
      `POST ${A}/roles/r1/assignments/remove`,
      { subjects },
    ],
    [() => access.listProjectApiKeys(P), `GET ${A}/api-keys`],
    [() => access.createProjectApiKey(P, { name: 'CI' }), `POST ${A}/api-keys`, { name: 'CI' }],
    [() => access.rotateProjectApiKey(P, 'k1'), `POST ${A}/api-keys/k1/rotate`],
    [() => access.revokeProjectApiKey(P, 'k1'), `DELETE ${A}/api-keys/k1`],
  ];
  return expectRequests(cases.map(([call, route, body]) => [call, route, body, { site: 'paris' }]));
});
