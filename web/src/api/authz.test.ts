import { describe, expect, it } from 'vitest';
import { mockApi, page } from '../test/app';
import { expectRequests } from '../test/endpoints';
import { getAuditRecord, listAuditRecords } from './audit';
import * as api from './authz';

const B = '/v1/authz';

describe('authz api', () => {
  it('loads the whole permission catalogue following cursors', async () => {
    const m = mockApi({
      [`GET ${B}/permissions`]: (c: { query: URLSearchParams }) =>
        c.query.get('cursor') ? page([{ name: 'b' }]) : page([{ name: 'a' }], 'next'),
    });
    const perms = await api.listAllPermissions();
    expect(perms.map((p) => p.name)).toEqual(['a', 'b']);
    expect(m.calls[0]?.query.get('limit')).toBe('200');
    expect(m.calls[1]?.query.get('cursor')).toBe('next');
  });

  it('calls the role, API key and login endpoints', () => {
    const grants = [{ permission: 'p', resource: 'r' }];
    const subjects = [{ kind: 'user' as const, id: 'u1' }];
    const key = { name: 'CI', allowed_cidrs: ['10.0.0.0/8'] };
    const R1 = `${B}/roles/r1`;
    return expectRequests([
      [() => api.listDirectoryRoles(), `GET ${B}/directory/roles`, undefined, { scope: 'global' }],
      [
        () => api.listDirectoryRoles({ projectId: 'p1', limit: 200 }),
        `GET ${B}/directory/roles`,
        undefined,
        { scope: 'project', project_id: 'p1', limit: '200' },
      ],
      [
        () => api.listRoles({ cursor: 'c' }),
        `GET ${B}/roles`,
        undefined,
        { scope: 'global', cursor: 'c' },
      ],
      [() => api.getRole('r1'), `GET ${R1}`],
      [() => api.createRole({ name: 'R' }), `POST ${B}/roles`, { name: 'R' }],
      [() => api.updateRole('r1', { name: 'S' }), `PATCH ${R1}`, { name: 'S' }],
      [() => api.deleteRole('r1'), `DELETE ${R1}`],
      [() => api.replaceRoleGrants('r1', grants), `PUT ${R1}/grants`, { grants }],
      [() => api.listRoleAssignments('r1', {}), `GET ${R1}/assignments`],
      [() => api.assignRole('r1', subjects), `POST ${R1}/assignments`, { subjects }],
      [() => api.unassignRole('r1', subjects), `POST ${R1}/assignments/remove`, { subjects }],
      [() => api.listMyApiKeys({}), `GET ${B}/me/api-keys`],
      [() => api.createMyApiKey(key), `POST ${B}/me/api-keys`, key],
      [() => api.rotateMyApiKey('k1'), `POST ${B}/me/api-keys/k1/rotate`],
      [() => api.revokeMyApiKey('k1'), `DELETE ${B}/me/api-keys/k1`],
      [
        () => api.listApiKeys({ owner_kind: 'user', limit: 5 }),
        `GET ${B}/api-keys`,
        undefined,
        { owner_kind: 'user', limit: '5' },
      ],
      [() => api.revokeApiKey('k1'), `DELETE ${B}/api-keys/k1`],
      [() => api.listMyLogins({ limit: 20 }), `GET ${B}/me/logins`, undefined, { limit: '20' }],
    ]);
  });

  it('calls the second factor endpoints', () => {
    const credential = { id: 'c1' } as unknown as RegistrationResponseJSON;
    const M = `${B}/me/mfa`;
    return expectRequests([
      [() => api.listMyMfaFactors({ cursor: 'c' }), `GET ${M}`, undefined, { cursor: 'c' }],
      [() => api.enrolTotp('Phone'), `POST ${M}/totp`, { name: 'Phone' }],
      [() => api.confirmTotp('f1', '123456'), `POST ${M}/totp/f1/confirm`, { code: '123456' }],
      [() => api.beginPasskey('Laptop'), `POST ${M}/webauthn/begin`, { name: 'Laptop' }],
      [
        () => api.finishPasskey('ch1', credential),
        `POST ${M}/webauthn/finish`,
        { challenge_id: 'ch1', credential },
      ],
      [() => api.deleteMyMfaFactor('f1'), `DELETE ${M}/f1`],
    ]);
  });

  it('calls the settings and audit endpoints', () => {
    const org = { association_name: 'A' } as Parameters<typeof api.putOrganization>[0];
    const filters = { action: 'members.member.read', from: '2026-01-01T00:00:00Z' };
    const S = `${B}/settings`;
    return expectRequests([
      [() => api.getOrganization(), `GET ${S}/organization`],
      [() => api.putOrganization(org), `PUT ${S}/organization`, org],
      [() => api.listSites(), `GET ${S}/sites`],
      [
        () => api.putSite({ id: 'paris', name: 'Paris', address: 'x' }),
        `PUT ${S}/sites/paris`,
        { name: 'Paris', address: 'x' },
      ],
      [() => api.deleteSite('paris'), `DELETE ${S}/sites/paris`],
      [() => listAuditRecords(filters), 'GET /v1/audit/records', undefined, filters],
      [() => getAuditRecord('a/b'), 'GET /v1/audit/records/a%2Fb'],
    ]);
  });
});
