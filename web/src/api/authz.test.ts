import { afterEach, describe, expect, it, vi } from 'vitest';
import { mockApi, noContent, page } from '../test/app';
import { getAuditRecord, listAuditRecords } from './audit';
import { stepUpUrl } from './auth';
import * as api from './authz';
import { download, request } from './client';

afterEach(() => {
  vi.unstubAllGlobals();
});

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

  it('reads the public role directory', async () => {
    const m = mockApi({ [`GET ${B}/directory/roles`]: page([]) });
    await api.listDirectoryRoles();
    await api.listDirectoryRoles({ projectId: 'p1', limit: 200 });
    expect(m.calls[0]?.query.get('scope')).toBe('global');
    expect(m.calls[1]?.query.get('scope')).toBe('project');
    expect(m.calls[1]?.query.get('project_id')).toBe('p1');
    expect(m.calls[1]?.query.get('limit')).toBe('200');
  });

  it('manages roles, grants and assignments', async () => {
    const m = mockApi({
      [`GET ${B}/roles`]: page([]),
      [`GET ${B}/roles/r1`]: {},
      [`POST ${B}/roles`]: {},
      [`PATCH ${B}/roles/r1`]: {},
      [`DELETE ${B}/roles/r1`]: noContent,
      [`PUT ${B}/roles/r1/grants`]: {},
      [`GET ${B}/roles/r1/assignments`]: page([]),
      [`POST ${B}/roles/r1/assignments`]: { items: [] },
      [`POST ${B}/roles/r1/assignments/remove`]: { removed: 1 },
    });
    const grants = [{ permission: 'p', resource: 'r' }];
    const subjects = [{ kind: 'user' as const, id: 'u1' }];
    await api.listRoles({ cursor: 'c' });
    await api.getRole('r1');
    await api.createRole({ name: 'R' });
    await api.updateRole('r1', { name: 'S' });
    await api.deleteRole('r1');
    await api.replaceRoleGrants('r1', grants);
    await api.listRoleAssignments('r1', {});
    await api.assignRole('r1', subjects);
    expect(await api.unassignRole('r1', subjects)).toEqual({ removed: 1 });
    expect(m.calls[0]?.query.get('scope')).toBe('global');
    expect(m.calls[0]?.query.get('cursor')).toBe('c');
    expect(m.calls[5]?.body).toEqual({ grants });
    expect(m.calls[7]?.body).toEqual({ subjects });
    expect(m.calls[8]?.body).toEqual({ subjects });
  });

  it('manages API keys and logins', async () => {
    const m = mockApi({
      [`GET ${B}/me/api-keys`]: page([]),
      [`POST ${B}/me/api-keys`]: { key: 'atl_x' },
      [`POST ${B}/me/api-keys/k1/rotate`]: { key: 'atl_y' },
      [`DELETE ${B}/me/api-keys/k1`]: noContent,
      [`GET ${B}/api-keys`]: page([]),
      [`DELETE ${B}/api-keys/k1`]: noContent,
      [`GET ${B}/me/logins`]: page([]),
    });
    await api.listMyApiKeys({});
    await api.createMyApiKey({ name: 'CI', allowed_cidrs: ['10.0.0.0/8'] });
    expect((await api.rotateMyApiKey('k1')).key).toBe('atl_y');
    await api.revokeMyApiKey('k1');
    await api.listApiKeys({ owner_kind: 'user', limit: 5 });
    await api.revokeApiKey('k1');
    await api.listMyLogins({ limit: 20 });
    expect(m.calls[1]?.body).toEqual({ name: 'CI', allowed_cidrs: ['10.0.0.0/8'] });
    expect(m.calls[4]?.query.get('owner_kind')).toBe('user');
    expect(m.calls[4]?.query.get('limit')).toBe('5');
    expect(m.calls[6]?.query.get('limit')).toBe('20');
  });

  it('manages organisation settings and sites', async () => {
    const m = mockApi({
      [`GET ${B}/settings/organization`]: {},
      [`PUT ${B}/settings/organization`]: {},
      [`GET ${B}/settings/sites`]: page([]),
      [`PUT ${B}/settings/sites/paris`]: {},
      [`DELETE ${B}/settings/sites/paris`]: noContent,
    });
    await api.getOrganization();
    const org = { association_name: 'A' } as Parameters<typeof api.putOrganization>[0];
    await api.putOrganization(org);
    await api.listSites();
    await api.putSite({ id: 'paris', name: 'Paris', address: 'x' });
    await api.deleteSite('paris');
    expect(m.calls[1]?.body).toEqual(org);
    expect(m.calls[3]?.body).toEqual({ name: 'Paris', address: 'x' });
    expect(m.calls[4]?.method).toBe('DELETE');
  });
});

describe('audit api', () => {
  it('lists records with filters and gets one record', async () => {
    const m = mockApi({
      'GET /v1/audit/records': page([]),
      'GET /v1/audit/records/a%2Fb': { id: 'a/b', verified: true },
    });
    await listAuditRecords({ action: 'members.member.read', from: '2026-01-01T00:00:00Z' });
    expect(m.calls[0]?.query.get('action')).toBe('members.member.read');
    expect(m.calls[0]?.query.get('from')).toBe('2026-01-01T00:00:00Z');
    expect((await getAuditRecord('a/b')).verified).toBe(true);
  });
});

describe('client download and auth helpers', () => {
  it('builds the step-up URL', () => {
    expect(stepUpUrl('/app/members?x=1')).toBe(
      'http://localhost:8080/v1/auth/step-up?redirect=%2Fapp%2Fmembers%3Fx%3D1',
    );
  });

  it('parses encoded file names and falls back', async () => {
    mockApi({
      'GET /a': () =>
        new Response('x', {
          headers: { 'Content-Disposition': "attachment; filename*=UTF-8''r%C3%A9sum%C3%A9.csv" },
        }),
      'GET /b': () => new Response('y'),
    });
    expect((await download('/a', 'fallback')).filename).toBe('résumé.csv');
    const res = await download('/b', 'fallback.json');
    expect(res.filename).toBe('fallback.json');
    expect(await res.blob.text()).toBe('y');
  });

  it('sends FormData bodies without a JSON content type', async () => {
    const m = mockApi({ 'POST /up': {} });
    const body = new FormData();
    await request('/up', { method: 'POST', body });
    const init = m.fn.mock.calls.at(-1)?.[1] as RequestInit;
    expect(init.body).toBe(body);
    expect((init.headers as Record<string, string>)['Content-Type']).toBeUndefined();
  });

  it('throws problems on download failure', async () => {
    mockApi({});
    await expect(download('/missing', 'f')).rejects.toMatchObject({ status: 404 });
  });
});
