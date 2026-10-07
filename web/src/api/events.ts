import { pageQuery, request } from './client';
import { publicApiUrl } from './config';
import type {
  CalEvent,
  CalendarTokenInfo,
  EventFilters,
  EventInput,
  EventPatch,
  IssuedCalendarToken,
  Occurrence,
  OccurrenceFilters,
} from './eventTypes';
import type { Page, PageParams } from './types';

const BASE = '/v1/events';
const enc = encodeURIComponent;

type Signal = AbortSignal | undefined;

export function listEvents(filters: EventFilters & PageParams, signal?: Signal) {
  const { limit, cursor, ...rest } = filters;
  return request<Page<CalEvent>>(BASE, {
    query: { ...rest, mine: rest.mine || undefined, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

/** Readable occurrences overlapping a window (busy ones are redacted). */
export function listOccurrences(filters: OccurrenceFilters & PageParams, signal?: Signal) {
  const { limit, cursor, ...rest } = filters;
  return request<Page<Occurrence>>(`${BASE}/occurrences`, {
    query: { ...rest, mine: rest.mine || undefined, ...pageQuery({ limit, cursor }) },
    signal,
  });
}

export function getEvent(id: string, signal?: Signal): Promise<CalEvent> {
  return request(`${BASE}/${enc(id)}`, { signal });
}

export function createEvent(input: EventInput): Promise<CalEvent> {
  return request(BASE, { method: 'POST', body: input });
}

/**
 * Patches an event loaded at `version`; rejects with a 409 `version_conflict` when it was
 * modified since.
 */
export function updateEvent(id: string, version: number, patch: EventPatch): Promise<CalEvent> {
  return request(`${BASE}/${enc(id)}`, { method: 'PATCH', body: { ...patch, version } });
}

/** Deletes an event loaded at `version` (409 `version_conflict` when modified since). */
export function deleteEvent(id: string, version: number): Promise<void> {
  return request(`${BASE}/${enc(id)}`, { method: 'DELETE', query: { version } });
}

/** Metadata of the caller's calendar token; rejects with a 404 when there is none. */
export function getCalendarToken(signal?: Signal): Promise<CalendarTokenInfo> {
  return request(`${BASE}/me/calendar-token`, { signal });
}

/** Issues or rotates the caller's calendar token (the previous one is revoked). */
export function issueCalendarToken(): Promise<IssuedCalendarToken> {
  return request(`${BASE}/me/calendar-token`, { method: 'POST' });
}

export function revokeCalendarToken(): Promise<void> {
  return request(`${BASE}/me/calendar-token`, { method: 'DELETE' });
}

/** Reconciles the Google calendar with every event. */
export function resyncGoogleCalendar(): Promise<{ checked: number }> {
  return request(`${BASE}/calendar/resync`, { method: 'POST' });
}

/** Public ICS feed URL, as reachable by calendar applications. */
export function publicCalendarUrl(): string {
  return `${publicApiUrl()}/v1/public/calendar.ics`;
}
