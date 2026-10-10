import { describe, expect, it } from 'vitest';
import { occurrence } from '../../../test/eventFixtures';
import { plainDateOf, slotOf, toIsoRange, toSxEvent } from './sxEvents';

describe('Schedule-X mapping', () => {
  it('maps timed, all-day and busy occurrences', () => {
    const timed = toSxEvent(
      occurrence({
        id: 'o1',
        event_id: 'E1',
        recurring: true,
        starts_at: '2026-10-08T16:00:00Z',
        ends_at: '2026-10-08T18:00:00Z',
      }),
      'Réservé',
    );
    expect(String(timed.start)).toBe('2026-10-08T18:00:00+02:00[Europe/Paris]');
    expect(timed.calendarId).toBe('event');
    expect(timed.eventId).toBe('E1');
    expect(timed.occurrenceStart).toBe('2026-10-08T16:00:00Z');

    const allDay = toSxEvent(
      occurrence({
        all_day: true,
        starts_at: '2026-10-08T00:00:00+02:00',
        ends_at: '2026-10-10T00:00:00+02:00',
      }),
      'Réservé',
    );
    expect(String(allDay.start)).toBe('2026-10-08');
    expect(String(allDay.end)).toBe('2026-10-09');

    const busy = toSxEvent(occurrence({ busy: true, title: 'Secret', location: 'A' }), 'Réservé');
    expect(busy.title).toBe('Réservé');
    expect(busy.location).toBeUndefined();
    expect(busy.calendarId).toBe('busy');
    expect(busy._options?.additionalClasses).toEqual(['is-busy']);
  });

  it('converts ranges, slots and dates', () => {
    const start = Temporal.ZonedDateTime.from('2026-10-05T00:00:00+02:00[Europe/Paris]');
    expect(toIsoRange({ start, end: start.add({ days: 7 }) })).toEqual({
      from: '2026-10-04T22:00:00Z',
      to: '2026-10-11T22:00:00Z',
    });
    expect(slotOf(start.add({ hours: 9, minutes: 30 }))).toEqual({
      start: '2026-10-05T09:30',
      end: '2026-10-05T10:30',
    });
    expect(slotOf(Temporal.PlainDate.from('2026-10-09'))).toEqual({
      start: '2026-10-09',
      end: '2026-10-09',
    });
    expect(String(plainDateOf('2026-02-03'))).toBe('2026-02-03');
    expect(String(plainDateOf('bad'))).toMatch(/^\d{4}-\d{2}-\d{2}$/);
    expect(String(plainDateOf(undefined))).toMatch(/^\d{4}-\d{2}-\d{2}$/);
  });

  it('includes the last minute of the day and respects daylight-saving changes', () => {
    const start = Temporal.ZonedDateTime.from('2026-10-25T00:00:00+02:00[Europe/Paris]');
    const end = Temporal.ZonedDateTime.from('2026-10-25T23:59:00+01:00[Europe/Paris]');
    expect(toIsoRange({ start, end })).toEqual({
      from: '2026-10-24T22:00:00Z',
      to: '2026-10-25T23:00:00Z',
    });
  });
});
