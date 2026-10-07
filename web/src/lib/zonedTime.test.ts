import { describe, expect, it } from 'vitest';
import { isoToZoned, timeZones, zonedToIso, zoneOffsetMinutes } from './zonedTime';

describe('zoned time', () => {
  it('converts wall-clock values to instants across DST', () => {
    expect(zonedToIso('2026-07-01T10:30', 'Europe/Paris')).toBe('2026-07-01T10:30:00+02:00');
    expect(zonedToIso('2026-12-01T10:30', 'Europe/Paris')).toBe('2026-12-01T10:30:00+01:00');
    expect(zonedToIso('2026-12-01', 'Europe/Paris')).toBe('2026-12-01T00:00:00+01:00');
    expect(zonedToIso('2026-03-01T08:00', 'America/New_York')).toBe('2026-03-01T08:00:00-05:00');
    expect(zonedToIso('2026-03-01T08:00', 'UTC')).toBe('2026-03-01T08:00:00+00:00');
    expect(zonedToIso('2026-03-01T08:00', 'Asia/Kolkata')).toBe('2026-03-01T08:00:00+05:30');
    expect(zonedToIso('nope', 'UTC')).toBe('');
  });

  it('converts instants to wall-clock values', () => {
    expect(isoToZoned('2026-07-01T08:30:00Z', 'Europe/Paris')).toBe('2026-07-01T10:30');
    expect(isoToZoned('2026-07-01T10:30:00+02:00', 'UTC')).toBe('2026-07-01T08:30');
    expect(isoToZoned(undefined, 'UTC')).toBe('');
    expect(isoToZoned('bad', 'UTC')).toBe('');
    expect(zoneOffsetMinutes(Date.parse('2026-01-01T00:00:00Z'), 'Europe/Paris')).toBe(60);
  });

  it('lists time zones with Europe/Paris', () => {
    expect(timeZones()).toContain('Europe/Paris');
  });
});
