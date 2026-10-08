import type { ApiKey, CatalogPermission, Role } from '../api/authzTypes';
import type { Member, Status } from '../api/memberTypes';
import type { Site } from '../api/types';

export const statuses: Status[] = [
  { id: 's2', key: 'board', label: 'Bureau', label_en: 'Board', auto_renew: true, position: 2 },
  { id: 's1', key: 'active', label: 'Actif', label_en: 'Active', auto_renew: true, position: 1 },
];

export const sites: Site[] = [
  { id: 'paris', name: 'Paris', address: '14 rue Voltaire' },
  { id: 'lyon', name: 'Lyon', address: '' },
];

export function member(overrides: Partial<Member> = {}): Member {
  return {
    id: 'm1',
    first_name: 'Grace',
    last_name: 'Hopper',
    display_name: 'Grace Hopper',
    workspace_email: 'grace.hopper@atelier.example',
    poles: ['tech'],
    site_ids: ['paris'],
    status: 'active',
    ...overrides,
  };
}

export const catalog: CatalogPermission[] = [
  { name: 'members.member.read', scope: 'global', elevated: false, sensitive: false },
  { name: 'members.member.read_private', scope: 'global', elevated: false, sensitive: true },
  { name: 'authz.apikey.read', scope: 'global', elevated: true, sensitive: false },
  { name: 'inventory.item.read', scope: 'global', elevated: false, sensitive: false },
];

export function role(overrides: Partial<Role> = {}): Role {
  return {
    id: 'r1',
    name: 'Coordinateur',
    description: 'Coordination',
    scope: 'global',
    system: false,
    grants: [{ permission: 'members.member.read', resource: 'atl:members:*:member/*' }],
    version: 1,
    ...overrides,
  };
}

export function apiKey(overrides: Partial<ApiKey> = {}): ApiKey {
  return {
    id: 'k1',
    prefix: 'abcd1234',
    owner_kind: 'user',
    owner_id: 'kc-1',
    name: 'CI',
    grants: [],
    ...overrides,
  };
}
