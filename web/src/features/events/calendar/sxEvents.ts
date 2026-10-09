import 'temporal-polyfill/global';
import type { CalendarEvent } from '@schedule-x/calendar';
import type { Occurrence } from '../../../api/eventTypes';
import type { PublicEvent } from '../../../api/types';
import { APP_TIME_ZONE } from '../../../lib/dates';

/** Schedule-X calendar ids (colour sets) used by the intranet. */
export const SX_CALENDARS = {
  event: 'event',
  guests: 'guests',
  private: 'private',
  busy: 'busy',
} as const;

/** Public entries and authenticated occurrences share the same calendar renderer. */
export type CalendarEntry = PublicEvent &
  Partial<Pick<Occurrence, 'event_id' | 'timezone' | 'recurring' | 'visibility'>>;

/** Visible window of the calendar as ISO instants (API `from` / `to`). */
export interface IsoRange {
  from: string;
  to: string;
}

/** Converts an API occurrence into a Schedule-X event (Paris time; all-day ends inclusive). */
export function toSxEvent(o: CalendarEntry, busyLabel: string): CalendarEvent {
  const zone = o.timezone || APP_TIME_ZONE;
  const start = Temporal.Instant.from(o.starts_at).toZonedDateTimeISO(zone);
  const end = Temporal.Instant.from(o.ends_at).toZonedDateTimeISO(zone);
  const base = {
    id: o.id,
    title: o.busy ? busyLabel : o.title,
    location: o.busy ? undefined : o.location || undefined,
    calendarId: o.busy
      ? SX_CALENDARS.busy
      : o.visibility === 'private'
        ? SX_CALENDARS.private
        : o.external_guests_allowed
          ? SX_CALENDARS.guests
          : SX_CALENDARS.event,
    eventId: o.event_id ?? o.id,
    occurrenceStart: o.recurring ? o.starts_at : undefined,
    busy: o.busy,
    _options: o.busy ? { additionalClasses: ['is-busy'], disableDND: true } : undefined,
  };
  if (o.all_day) {
    const first = start.toPlainDate();
    const exclusiveEnd = end.toPlainDate();
    const last =
      Temporal.PlainDate.compare(exclusiveEnd, first) > 0
        ? exclusiveEnd.subtract({ days: 1 })
        : first;
    return { ...base, start: first, end: last };
  }
  return {
    ...base,
    start: start.withTimeZone(APP_TIME_ZONE),
    end: end.withTimeZone(APP_TIME_ZONE),
  };
}

/** Schedule-X range (zoned date-times) → API window. */
export function toIsoRange(range: {
  start: Temporal.ZonedDateTime;
  end: Temporal.ZonedDateTime;
}): IsoRange {
  // Schedule-X ends its displayed days at 23:59; the API upper bound is exclusive.
  const end =
    range.end.hour === 23 && range.end.minute === 59
      ? range.end.add({ days: 1 }).startOfDay()
      : range.end;
  return { from: range.start.toInstant().toString(), to: end.toInstant().toString() };
}

/** `YYYY-MM-DDTHH:mm` of a zoned date-time (event form local values). */
export function toLocalMinute(dateTime: Temporal.ZonedDateTime): string {
  return dateTime.toPlainDateTime().toString({ smallestUnit: 'minute' });
}

/** Prefilled slot of the creation modal for a clicked time (1 hour) or day (all day). */
export function slotOf(value: Temporal.ZonedDateTime | Temporal.PlainDate): {
  start: string;
  end: string;
} {
  if (value instanceof Temporal.PlainDate) {
    const day = value.toString();
    return { start: day, end: day };
  }
  return { start: toLocalMinute(value), end: toLocalMinute(value.add({ hours: 1 })) };
}

/** Initial selected date of the calendar (`YYYY-MM-DD`, today when invalid). */
export function plainDateOf(day: string | undefined): Temporal.PlainDate {
  try {
    return day ? Temporal.PlainDate.from(day) : Temporal.Now.plainDateISO(APP_TIME_ZONE);
  } catch {
    return Temporal.Now.plainDateISO(APP_TIME_ZONE);
  }
}
