function number(value: string | null): number | undefined {
  if (!value?.trim()) return undefined;
  const parsed = Number(value);
  return Number.isFinite(parsed) && parsed >= 0 ? parsed : undefined;
}

function retryAfter(value: string | null, now: number, serverNow: number): number {
  const seconds = number(value);
  if (seconds !== undefined) return now + seconds * 1000;
  const date = Date.parse(value ?? '');
  return Number.isFinite(date) ? now + Math.max(0, date - serverNow) : 0;
}

/** Shared pacing and cooldown for the anonymous IGN API; headers may be hidden by CORS. */
export class AddressRateLimit {
  private nextStart = 0;
  private blockedUntil = 0;
  private interval = 1000;
  private failures = 0;

  delay(): number {
    return Math.max(0, this.nextStart - Date.now(), this.blockedUntil - Date.now());
  }

  started(): void {
    this.nextStart = Date.now() + this.interval;
  }

  response(response: Response): void {
    const { headers, status } = response;
    const now = Date.now();
    const serverDate = Date.parse(headers.get('Date') ?? '');
    const serverNow = Number.isFinite(serverDate) ? serverDate : now;
    const policies = (
      headers.get('RateLimit-Limit') ??
      headers.get('X-RateLimit-Limit') ??
      ''
    ).split(',');
    for (const policy of policies) {
      const limit = number(policy.split(';')[0]?.trim() ?? null);
      const window = number(/;\s*w=(\d+)/.exec(policy)?.[1] ?? null) ?? 1;
      if (limit) this.interval = Math.max(this.interval, Math.ceil((window * 1000) / limit));
    }
    const perSecond = number(headers.get('X-RateLimit-Limit-Second'));
    if (perSecond && perSecond < 1) {
      this.interval = Math.max(this.interval, Math.ceil(1000 / perSecond));
      this.nextStart = Math.max(this.nextStart, now + this.interval);
    }
    const remaining = number(
      headers.get('RateLimit-Remaining') ?? headers.get('X-RateLimit-Remaining'),
    );
    const secondRemaining = number(headers.get('X-RateLimit-Remaining-Second'));
    const reset = number(headers.get('RateLimit-Reset'));
    const legacyReset = number(headers.get('X-RateLimit-Reset'));
    let until = retryAfter(headers.get('Retry-After'), now, serverNow);
    if (remaining === 0 || secondRemaining === 0 || status === 429) {
      if (reset !== undefined) until = Math.max(until, now + reset * 1000);
      if (legacyReset !== undefined) {
        // Legacy implementations use either Unix seconds or a relative delay.
        until = Math.max(
          until,
          legacyReset > 1e9 ? now + legacyReset * 1000 - serverNow : now + legacyReset * 1000,
        );
      }
      if (until <= now) until = now + (status === 429 ? 5000 : 1000);
    }
    this.nextStart = Math.max(this.nextStart, now + this.interval);
    if (until > now) this.blockedUntil = Math.max(this.blockedUntil, until + 100);
  }

  failed(): void {
    const delay = Math.min(60_000, 2000 * 2 ** Math.min(this.failures++, 5));
    this.blockedUntil = Math.max(this.blockedUntil, Date.now() + delay);
  }

  succeeded(): void {
    this.failures = 0;
  }
}
