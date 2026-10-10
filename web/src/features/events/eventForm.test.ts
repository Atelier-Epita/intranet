import { describe, expect, it } from 'vitest';
import { calEvent } from '../../test/eventFixtures';
import {
  bounds,
  EMPTY_EVENT,
  formFieldErrors,
  toInput,
  toPatch,
  validateEvent,
  valuesOf,
  withAllDay,
} from './eventForm';
import { NO_RECURRENCE } from './rrule';

const filled = {
  ...EMPTY_EVENT,
  title: ' Réunion ',
  start: '2026-10-08T18:00',
  end: '2026-10-08T20:00',
  site_id: 'paris',
};

describe('eventForm', () => {
  it('validates required fields, dates and limits', () => {
    expect(validateEvent(EMPTY_EVENT)).toEqual({
      title: 'required',
      site_id: 'required',
      start: 'required',
      end: 'required',
    });
    expect(validateEvent(filled)).toEqual({});
    expect(
      validateEvent({
        ...filled,
        title: 'x'.repeat(201),
        end: '2026-10-08T17:00',
        project_id: 'nope',
        recurrence: { ...NO_RECURRENCE, freq: 'daily', interval: 'x' },
      }),
    ).toEqual({
      title: 'max',
      end: 'gtefield',
      project_id: 'invalid',
      'recurrence.interval': 'invalid',
    });
    expect(validateEvent({ ...filled, end: '2027-03-01T00:00' }).end).toBe('span');
    expect(validateEvent({ ...filled, start: 'bad' }).start).toBe('datetime');
  });

  it('converts timed and all-day values', () => {
    expect(bounds(filled)).toEqual({
      starts_at: '2026-10-08T18:00:00+02:00',
      ends_at: '2026-10-08T20:00:00+02:00',
    });
    const allDay = withAllDay(filled, true);
    expect(allDay).toMatchObject({ all_day: true, start: '2026-10-08', end: '2026-10-08' });
    expect(bounds(allDay)).toEqual({
      starts_at: '2026-10-08T00:00:00+02:00',
      ends_at: '2026-10-09T00:00:00+02:00',
    });
    expect(withAllDay(allDay, false)).toMatchObject({
      start: '2026-10-08T09:00',
      end: '2026-10-08T10:00',
    });
    expect(withAllDay(filled, false)).toBe(filled);
  });

  it('builds the creation body; public events drop invitees', () => {
    const input = toInput({
      ...filled,
      visibility: 'public',
      user_ids: ['u1'],
      show_as_busy: true,
      recurrence: { ...NO_RECURRENCE, freq: 'monthly' },
    });
    expect(input).toMatchObject({
      title: 'Réunion',
      description: undefined,
      timezone: 'Europe/Paris',
      recurrence: { rrule: 'FREQ=MONTHLY', exdates: [] },
      invitees: { user_ids: [], role_ids: [], project_role_ids: [] },
      show_as_busy: false,
    });
    const priv = toInput({
      ...filled,
      visibility: 'private',
      user_ids: ['u1'],
      invite_read_private_holders: true,
    });
    expect(priv).toMatchObject({
      recurrence: undefined,
      invitees: { user_ids: ['u1'] },
      invite_read_private_holders: true,
    });
  });

  it('round-trips an event and clears the recurrence on patch', () => {
    const event = calEvent({
      all_day: true,
      starts_at: '2026-10-08T00:00:00+02:00',
      ends_at: '2026-10-10T00:00:00+02:00',
      invitees: { user_ids: ['u1'], role_ids: ['r1'] },
      recurrence: { rrule: 'FREQ=WEEKLY;BYDAY=TH', exdates: ['2026-10-15T00:00:00+02:00'] },
    });
    const v = valuesOf(event);
    expect(v).toMatchObject({
      start: '2026-10-08',
      end: '2026-10-09',
      user_ids: ['u1'],
      role_ids: ['r1'],
      project_role_ids: [],
    });
    expect(toPatch(v).recurrence).toEqual({
      rrule: 'FREQ=WEEKLY;BYDAY=TH',
      exdates: ['2026-10-15T00:00:00+02:00'],
    });
    expect(toPatch({ ...v, recurrence: NO_RECURRENCE })).toMatchObject({
      recurrence: { rrule: '' },
      project_id: '',
      location: 'Salle A',
    });
    expect(valuesOf(calEvent({ timezone: '' })).timezone).toBe('Europe/Paris');
  });

  it('maps server field names', () => {
    expect(formFieldErrors({ starts_at: 'x', title: 'y', rrule: 'z' })).toEqual({
      start: 'x',
      title: 'y',
      'recurrence.custom': 'z',
    });
  });
});
