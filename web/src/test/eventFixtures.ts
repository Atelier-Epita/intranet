import type { CalEvent, Occurrence } from '../api/eventTypes';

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
