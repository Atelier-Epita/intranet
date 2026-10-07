/** Event visibility: public events are listed anonymously, private ones only to invitees. */
export type Visibility = 'public' | 'private';

export const VISIBILITIES: readonly Visibility[] = ['public', 'private'];

/** RFC 5545 recurrence rule (without DTSTART) and excluded occurrence starts. */
export interface Recurrence {
  rrule: string;
  exdates?: string[];
}

/** Invited members (Keycloak IDs), global roles and project roles of a private event. */
export interface Invitees {
  user_ids?: string[];
  role_ids?: string[];
  project_role_ids?: string[];
}

export interface EventInput {
  title: string;
  description?: string;
  starts_at: string;
  ends_at: string;
  all_day?: boolean;
  timezone?: string;
  site_id: string;
  location?: string;
  item_ids?: string[];
  project_id?: string;
  visibility?: Visibility;
  external_guests_allowed?: boolean;
  recurrence?: Recurrence;
  invitees?: Invitees;
  invite_read_private_holders?: boolean;
  show_as_busy?: boolean;
}

/** Partial update; an empty `recurrence.rrule` makes the event a single event. */
export type EventPatch = Partial<EventInput>;

export interface CalEvent extends EventInput {
  id: string;
  version: number;
  timezone: string;
  visibility: Visibility;
  item_ids: string[];
  invitees: Invitees;
  invite_read_private_holders: boolean;
  show_as_busy: boolean;
  /** Redacted view of a private event shown as reserved. */
  busy: boolean;
  created_by: string;
  created_at: string;
  updated_at: string;
}

/** One occurrence of an event in a time window. */
export interface Occurrence {
  /** Event ID, suffixed with `:<start unix seconds>` for recurring events. */
  id: string;
  event_id: string;
  title: string;
  description: string;
  starts_at: string;
  ends_at: string;
  all_day: boolean;
  timezone: string;
  site_id: string;
  location: string;
  external_guests_allowed: boolean;
  visibility: Visibility;
  project_id?: string;
  item_ids: string[];
  recurring: boolean;
  created_by: string;
  busy: boolean;
}

export interface EventFilters {
  site?: string;
  project?: string;
  mine?: boolean;
}

export interface OccurrenceFilters extends EventFilters {
  from?: string;
  to?: string;
}

export interface CalendarTokenInfo {
  created_at: string;
}

/** Freshly issued calendar token, shown once. */
export interface IssuedCalendarToken extends CalendarTokenInfo {
  token: string;
  url: string;
}
