import { describe, expect, it } from 'vitest';
import { ulid } from './ulid';

describe('ulid', () => {
  it('encodes the time first, then something random', () => {
    expect(ulid(0)).toMatch(/^0{10}[0-9A-HJKMNP-TV-Z]{16}$/);
    expect(ulid(1469918176385).slice(0, 10)).toBe('01ARYZ6S41');
    expect(ulid()).not.toBe(ulid());
  });
});
