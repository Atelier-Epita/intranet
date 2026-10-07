import type { CalEvent, EventInput, EventPatch, Visibility } from '../../api/eventTypes';
import { APP_TIME_ZONE, addDays } from '../../lib/dates';
import { isoToZoned, zonedToIso } from '../../lib/zonedTime';
import {
  buildRrule,
  NO_RECURRENCE,
  parseRecurrence,
  type RecurrenceValues,
  validateRecurrence,
} from './rrule';

/** Editable values of the event form. Dates are wall-clock values of `timezone`. */
export interface EventValues {
  title: string;
  description: string;
  all_day: boolean;
  /** `YYYY-MM-DDTHH:mm`, or `YYYY-MM-DD` for all-day events. */
  start: string;
  /** End, exclusive for timed events and inclusive (last day) for all-day events. */
  end: string;
  timezone: string;
  site_id: string;
  location: string;
  item_ids: string[];
  project_id: string;
  visibility: Visibility;
  external_guests_allowed: boolean;
  user_ids: string[];
  role_ids: string[];
  project_role_ids: string[];
  invite_read_private_holders: boolean;
  show_as_busy: boolean;
  recurrence: RecurrenceValues;
}

export const EMPTY_EVENT: EventValues = {
  title: '',
  description: '',
  all_day: false,
  start: '',
  end: '',
  timezone: APP_TIME_ZONE,
  site_id: '',
  location: '',
  item_ids: [],
  project_id: '',
  visibility: 'private',
  external_guests_allowed: false,
  user_ids: [],
  role_ids: [],
  project_role_ids: [],
  invite_read_private_holders: false,
  show_as_busy: false,
  recurrence: NO_RECURRENCE,
};

export const ULID = /^[0-9A-HJKMNP-TV-Z]{26}$/i;

/** Form values of an existing event. */
export function valuesOf(event: CalEvent): EventValues {
  const tz = event.timezone || APP_TIME_ZONE;
  const start = isoToZoned(event.starts_at, tz);
  const end = isoToZoned(event.ends_at, tz);
  return {
    title: event.title,
    description: event.description ?? '',
    all_day: Boolean(event.all_day),
    start: event.all_day ? start.slice(0, 10) : start,
    // All-day ends are exclusive midnights: the form shows the last day.
    end: event.all_day ? addDays(end.slice(0, 10), -1) : end,
    timezone: tz,
    site_id: event.site_id,
    location: event.location ?? '',
    item_ids: event.item_ids ?? [],
    project_id: event.project_id ?? '',
    visibility: event.visibility,
    external_guests_allowed: Boolean(event.external_guests_allowed),
    user_ids: event.invitees?.user_ids ?? [],
    role_ids: event.invitees?.role_ids ?? [],
    project_role_ids: event.invitees?.project_role_ids ?? [],
    invite_read_private_holders: event.invite_read_private_holders,
    show_as_busy: event.show_as_busy,
    recurrence: parseRecurrence(event.recurrence?.rrule, event.recurrence?.exdates, tz),
  };
}

/** Switches between timed and all-day values, keeping the days. */
export function withAllDay(v: EventValues, allDay: boolean): EventValues {
  if (allDay === v.all_day) return v;
  if (allDay) return { ...v, all_day: true, start: v.start.slice(0, 10), end: v.end.slice(0, 10) };
  const start = v.start ? `${v.start}T09:00` : '';
  const end = v.end ? `${v.end}T10:00` : '';
  return { ...v, all_day: false, start, end };
}

/** RFC 3339 bounds of the values ('' when invalid). */
export function bounds(v: EventValues): { starts_at: string; ends_at: string } {
  if (v.all_day) {
    return {
      starts_at: zonedToIso(v.start.slice(0, 10), v.timezone),
      ends_at: v.end ? zonedToIso(addDays(v.end.slice(0, 10), 1), v.timezone) : '',
    };
  }
  return { starts_at: zonedToIso(v.start, v.timezone), ends_at: zonedToIso(v.end, v.timezone) };
}

const MAX_SPAN_MS = 92 * 86_400_000;

/** Client-side validation mirroring the events schema limits. */
export function validateEvent(v: EventValues): Record<string, string> {
  const errors: Record<string, string> = {};
  if (!v.title.trim()) errors.title = 'required';
  else if (v.title.length > 200) errors.title = 'max';
  if (v.description.length > 10_000) errors.description = 'max';
  if (v.location.length > 200) errors.location = 'max';
  if (!v.site_id) errors.site_id = 'required';
  if (v.project_id.trim() && !ULID.test(v.project_id.trim())) errors.project_id = 'invalid';
  const { starts_at, ends_at } = bounds(v);
  if (!starts_at) errors.start = v.start ? 'datetime' : 'required';
  if (!ends_at) errors.end = v.end ? 'datetime' : 'required';
  if (starts_at && ends_at) {
    const span = Date.parse(ends_at) - Date.parse(starts_at);
    if (span <= 0) errors.end = 'gtefield';
    else if (span > MAX_SPAN_MS) errors.end = 'span';
  }
  for (const [key, code] of Object.entries(
    validateRecurrence(v.recurrence, v.start.slice(0, 10)),
  )) {
    errors[`recurrence.${key}`] = code;
  }
  return errors;
}

function privacy(v: EventValues) {
  const isPrivate = v.visibility === 'private';
  return {
    invitees: {
      user_ids: isPrivate ? v.user_ids : [],
      role_ids: isPrivate ? v.role_ids : [],
      project_role_ids: isPrivate ? v.project_role_ids : [],
    },
    invite_read_private_holders: isPrivate && v.invite_read_private_holders,
    show_as_busy: isPrivate && v.show_as_busy,
  };
}

function recurrence(v: EventValues) {
  return { rrule: buildRrule(v.recurrence, v.timezone), exdates: v.recurrence.exdates };
}

/** Creation body. */
export function toInput(v: EventValues): EventInput {
  const rec = recurrence(v);
  return {
    title: v.title.trim(),
    description: v.description.trim() || undefined,
    ...bounds(v),
    all_day: v.all_day,
    timezone: v.timezone,
    site_id: v.site_id,
    location: v.location.trim() || undefined,
    item_ids: v.item_ids,
    project_id: v.project_id.trim() || undefined,
    visibility: v.visibility,
    external_guests_allowed: v.external_guests_allowed,
    recurrence: rec.rrule ? rec : undefined,
    ...privacy(v),
  };
}

/** Full update body (every editable field is sent; an empty rrule removes the recurrence). */
export function toPatch(v: EventValues): EventPatch {
  const rec = recurrence(v);
  return {
    ...toInput(v),
    description: v.description.trim(),
    location: v.location.trim(),
    project_id: v.project_id.trim(),
    recurrence: rec.rrule ? rec : { rrule: '' },
  };
}

const SERVER_FIELDS: Record<string, string> = {
  starts_at: 'start',
  ends_at: 'end',
  rrule: 'recurrence.custom',
  'recurrence.rrule': 'recurrence.custom',
};

/** Maps server field names (`starts_at`, …) to the form field names. */
export function formFieldErrors(fields: Record<string, string>): Record<string, string> {
  return Object.fromEntries(Object.entries(fields).map(([k, v]) => [SERVER_FIELDS[k] ?? k, v]));
}
