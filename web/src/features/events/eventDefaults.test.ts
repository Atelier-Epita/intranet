import { describe, expect, it } from 'vitest';
import { suggestedEnd, withStart } from './eventDefaults';
import { EMPTY_EVENT } from './eventForm';

describe('event defaults', () => {
  it('creates public events and rolls a one-hour end across midnight and month boundaries', () => {
    expect(EMPTY_EVENT.visibility).toBe('public');
    const first = withStart(EMPTY_EVENT, '2026-10-31T23:30');
    expect(first.end).toBe('2026-11-01T00:30');
    expect(withStart(first, '2026-11-02T10:15').end).toBe('2026-11-02T11:15');
  });

  it('keeps valid custom ends and repairs them when the start moves past them', () => {
    const custom = { ...EMPTY_EVENT, start: '2026-10-08T09:00', end: '2026-10-08T12:00' };
    expect(withStart(custom, '2026-10-08T10:00').end).toBe(custom.end);
    expect(withStart(custom, '2026-10-08T12:30').end).toBe('2026-10-08T13:30');
  });

  it('handles all-day and incomplete inputs without fabricating invalid dates', () => {
    expect(withStart({ ...EMPTY_EVENT, all_day: true }, '2026-10-31').end).toBe('2026-10-31');
    expect(suggestedEnd('bad', false, 'Europe/Paris')).toBe('');
    expect(withStart(withStart(EMPTY_EVENT, '2026-10-08T09:00'), '').end).toBe('');
  });

  it('skips nonexistent wall-clock hours at the Paris daylight-saving transition', () => {
    expect(suggestedEnd('2026-03-29T01:30', false, 'Europe/Paris')).toBe('2026-03-29T03:30');
    expect(suggestedEnd('2026-10-25T02:30', false, 'Europe/Paris')).toBe('2026-10-25T03:30');
  });
});
