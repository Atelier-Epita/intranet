import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { AddressRateLimit } from './addressRateLimit';

beforeEach(() => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date('2026-10-10T12:00:00Z'));
});
afterEach(() => vi.useRealTimers());

it('honors HTTP-date Retry-After using the server clock and does not shorten existing cooldowns', () => {
  const rate = new AddressRateLimit();
  rate.response(
    new Response(null, {
      status: 503,
      headers: {
        Date: 'Sat, 10 Oct 2026 11:00:00 GMT',
        'Retry-After': 'Sat, 10 Oct 2026 11:00:10 GMT',
      },
    }),
  );
  expect(rate.delay()).toBe(10_100);
  rate.response(new Response(null));
  rate.succeeded();
  expect(rate.delay()).toBe(10_100);
});

it.each([
  [
    {
      'X-RateLimit-Remaining': '0',
      'X-RateLimit-Reset': String(Date.parse('2026-10-10T12:00:04Z') / 1000),
    },
    4100,
  ],
  [{ 'X-RateLimit-Remaining-Second': '0' }, 1100],
  [{ 'RateLimit-Limit': '10, 2;w=60' }, 30_000],
  [{ 'Retry-After': 'invalid', 'RateLimit-Reset': 'NaN' }, 5100],
] as const)('handles quota headers %o', (headers, delay) => {
  const rate = new AddressRateLimit();
  rate.response(new Response(null, { status: 'Retry-After' in headers ? 429 : 200, headers }));
  expect(rate.delay()).toBe(delay);
});
