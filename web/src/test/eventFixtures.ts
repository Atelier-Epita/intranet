import type { RoleEntry } from '../api/authzTypes';
import type { CalEvent, Occurrence } from '../api/eventTypes';
import type { DirectoryEntry } from '../api/memberTypes';
import { type ApiCall, page, problem } from './app';

const ULID = '01J0000000000000000000000A';

/** A private single event created by the test user (`kc-1`). */
export function calEvent(overrides: Partial<CalEvent> = {}): CalEvent {
  return {
    id: ULID,
    version: 2,
    title: 'Atelier soudure',
    description: 'Apportez vos lunettes',
    starts_at: '2026-10-08T18:00:00+02:00',
    ends_at: '2026-10-08T20:00:00+02:00',
    all_day: false,
    timezone: 'Europe/Paris',
    site_id: 'paris',
    location: 'Salle A',
    item_ids: [],
    visibility: 'private',
    external_guests_allowed: false,
    invitees: {},
    invite_read_private_holders: false,
    show_as_busy: false,
    busy: false,
    created_by: 'kc-1',
    created_at: '2026-10-01T10:00:00+02:00',
    updated_at: '2026-10-01T10:00:00+02:00',
    ...overrides,
  };
}

export function occurrence(overrides: Partial<Occurrence> = {}): Occurrence {
  return {
    id: ULID,
    event_id: ULID,
    title: 'Atelier soudure',
    description: '',
    starts_at: '2026-10-08T18:00:00+02:00',
    ends_at: '2026-10-08T20:00:00+02:00',
    all_day: false,
    timezone: 'Europe/Paris',
    site_id: 'paris',
    location: 'Salle A',
    external_guests_allowed: false,
    visibility: 'public',
    item_ids: [],
    recurring: false,
    created_by: 'kc-1',
    busy: false,
    ...overrides,
  };
}

/**
 * Mock routes of the member and role directories: `q` matches display names, `ids` resolves
 * members, project roles are keyed by project (403 for other projects).
 */
export function directoryRoutes(
  members: DirectoryEntry[],
  globalRoles: RoleEntry[],
  projectRoles: Record<string, RoleEntry[]> = {},
) {
  return {
    'GET /v1/members/directory': ({ query }: ApiCall) => {
      const ids = query.get('ids')?.split(',');
      const q = query.get('q')?.toLowerCase() ?? '';
      return page(
        members.filter((m) =>
          ids ? ids.includes(m.id) : m.display_name.toLowerCase().includes(q),
        ),
      );
    },
    'GET /v1/authz/directory/roles': ({ query }: ApiCall) => {
      if (query.get('scope') !== 'project') return page(globalRoles);
      const roles = projectRoles[query.get('project_id') ?? ''];
      return roles ? page(roles) : problem(403, 'forbidden');
    },
  };
}
