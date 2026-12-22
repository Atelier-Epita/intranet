import { enc, http, listPage, type Signal } from './client';
import { publicApiUrl } from './config';
import type {
  CalEvent,
  CalendarTokenInfo,
  EventInput,
  EventPatch,
  IssuedCalendarToken,
  Occurrence,
  OccurrenceFilters,
} from './eventTypes';
import type { PageParams } from './types';

const BASE = '/v1/events';

/** Readable occurrences overlapping a window (busy ones are redacted). */
export const listOccurrences = (filters: OccurrenceFilters & PageParams, signal?: Signal) =>
  listPage<Occurrence>(
    `${BASE}/occurrences`,
    { ...filters, mine: filters.mine || undefined },
    signal,
  );

export const getEvent = (id: string, signal?: Signal) =>
  http.get<CalEvent>(`${BASE}/${enc(id)}`, signal);

export const createEvent = (input: EventInput) => http.post<CalEvent>(BASE, input);

/**
 * Patches an event loaded at `version`; rejects with a 409 `version_conflict` when it was
 * modified since.
 */
export const updateEvent = (id: string, version: number, patch: EventPatch) =>
  http.patch<CalEvent>(`${BASE}/${enc(id)}`, { ...patch, version });

/** Deletes an event loaded at `version` (409 `version_conflict` when modified since). */
export const deleteEvent = (id: string, version: number) =>
  http.delete(`${BASE}/${enc(id)}`, { version });

/** Metadata of the caller's calendar token; rejects with a 404 when there is none. */
export const getCalendarToken = (signal?: Signal) =>
  http.get<CalendarTokenInfo>(`${BASE}/me/calendar-token`, signal);

/** Issues or rotates the caller's calendar token (the previous one is revoked). */
export const issueCalendarToken = () => http.post<IssuedCalendarToken>(`${BASE}/me/calendar-token`);

export const revokeCalendarToken = () => http.delete(`${BASE}/me/calendar-token`);

/** Public ICS feed URL, as reachable by calendar applications. */
export function publicCalendarUrl(): string {
  return `${publicApiUrl()}/v1/public/calendar.ics`;
}
