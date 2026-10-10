import { describe, expect, it } from 'vitest';
import { defaultDue } from './queries';

describe('borrowing default due date', () => {
  it('uses tomorrow at the same local time rather than a fixed week-long loan', () => {
    const now = new Date(2026, 9, 31, 23, 30);
    expect(defaultDue(now)).toBe('2026-11-01T23:30');
    expect(now.getDate()).toBe(31);
    expect(defaultDue(new Date(2026, 11, 31, 10, 15))).toBe('2027-01-01T10:15');
  });
});
