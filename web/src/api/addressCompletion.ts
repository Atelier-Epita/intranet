import { AddressRateLimit } from './addressRateLimit';

/** Postal suggestion from IGN (the API's `country` field is a result type, not an ISO code). */
export interface AddressSuggestion {
  label: string;
  line1: string;
  postalCode: string;
  city: string;
}

/** Locality already entered in the surrounding address form. */
export interface AddressHints {
  postalCode?: string;
  city?: string;
}

/** A complete postal code takes precedence over a possibly outdated city field. */
export function normalizeAddressHints(hints: AddressHints = {}) {
  const postalCode = hints.postalCode?.trim() ?? '';
  return {
    postalCode: /^\d{5}$/.test(postalCode) ? postalCode : '',
    city: /^\d{5}$/.test(postalCode) ? '' : (hints.city?.trim().replace(/\s+/g, ' ') ?? ''),
  };
}

const DEFAULT_URL = 'https://data.geopf.fr/geocodage/completion/';
const CACHE_TTL = 5 * 60_000;
const CACHE_SIZE = 100;

function wait(ms: number, signal: AbortSignal): Promise<void> {
  if (signal.aborted || ms <= 0) return Promise.resolve();
  return new Promise((resolve) => {
    const done = () => {
      clearTimeout(timer);
      signal.removeEventListener('abort', done);
      resolve();
    };
    // Recheck long server cooldowns rather than overflowing setTimeout's signed integer.
    const timer = setTimeout(done, Math.min(ms, 2_147_483_647));
    signal.addEventListener('abort', done, { once: true });
  });
}

function suggestions(body: unknown): AddressSuggestion[] {
  if (
    !body ||
    typeof body !== 'object' ||
    !('status' in body) ||
    body.status !== 'OK' ||
    !('results' in body) ||
    !Array.isArray(body.results)
  ) {
    throw new Error('Invalid address response');
  }
  const out = new Map<string, AddressSuggestion>();
  for (const value of body.results) {
    if (
      !value ||
      typeof value !== 'object' ||
      value.country !== 'StreetAddress' ||
      typeof value.fulltext !== 'string' ||
      !value.fulltext.trim() ||
      typeof value.city !== 'string' ||
      typeof value.zipcode !== 'string' ||
      !/^\d{5}$/.test(value.zipcode)
    )
      continue;
    const label = value.fulltext.trim();
    // `street` omits the house number. Strip the postal/city suffix from fulltext instead.
    const suffix = `, ${value.zipcode} ${value.city}`;
    const line1 = label.endsWith(suffix) ? label.slice(0, -suffix.length) : label.split(',')[0];
    if (!line1 || !value.city.trim() || label.length > 500) continue;
    out.set(label, { label, line1, postalCode: value.zipcode, city: value.city });
    if (out.size === 5) break;
  }
  if (body.results.length && !out.size) throw new Error('Invalid address suggestions');
  return [...out.values()];
}

/** Creates an isolated, serial request queue with an in-memory cache and shared backoff. */
export function createAddressCompletionClient() {
  const rate = new AddressRateLimit();
  const cache = new Map<string, { until: number; items: AddressSuggestion[] }>();
  let queue = Promise.resolve();

  async function attempt(
    text: string,
    postalCode: string,
    key: string,
    signal: AbortSignal,
  ): Promise<AddressSuggestion[] | undefined> {
    if (signal.aborted) return [];
    const cached = cache.get(key);
    if (cached && cached.until > Date.now()) return cached.items;
    cache.delete(key);
    while (!signal.aborted && rate.delay() > 0) await wait(rate.delay(), signal);
    if (signal.aborted) return [];

    const controller = new AbortController();
    const abort = () => controller.abort();
    signal.addEventListener('abort', abort, { once: true });
    const timeout = setTimeout(abort, 5000);
    try {
      const url = new URL(import.meta.env.VITE_ADDRESS_COMPLETION_URL || DEFAULT_URL);
      url.searchParams.set('text', text);
      url.searchParams.set('type', 'StreetAddress');
      url.searchParams.set('maximumResponses', '5');
      if (postalCode) url.searchParams.set('zipcode', postalCode);
      rate.started();
      // Direct browser request, deliberately independent of the authenticated API client.
      const response = await fetch(url, {
        signal: controller.signal,
        credentials: 'omit',
        referrerPolicy: 'no-referrer',
      });
      rate.response(response);
      if (!response.ok) throw new Error('Address lookup unavailable');
      const items = suggestions(await response.json());
      if (signal.aborted) return [];
      rate.succeeded();
      cache.set(key, { until: Date.now() + CACHE_TTL, items });
      if (cache.size > CACHE_SIZE) cache.delete(cache.keys().next().value as string);
      return items;
    } catch {
      if (signal.aborted) return [];
      rate.failed();
      return undefined;
    } finally {
      clearTimeout(timeout);
      signal.removeEventListener('abort', abort);
    }
  }

  return async (
    value: string,
    signal: AbortSignal,
    hints: AddressHints = {},
  ): Promise<AddressSuggestion[]> => {
    const street = value.trim().replace(/\s+/g, ' ');
    const { postalCode, city } = normalizeAddressHints(hints);
    const text = [street, city].filter(Boolean).join(' ');
    if (typeof window === 'undefined' || street.length < 3 || text.length > 200 || signal.aborted)
      return [];
    const key = JSON.stringify([text.toLocaleLowerCase('fr'), postalCode]);
    while (!signal.aborted) {
      // Recheck the cache inside the queue: simultaneous equal searches use one HTTP call.
      const result = queue.then(() => attempt(text, postalCode, key, signal));
      queue = result.then(
        () => undefined,
        () => undefined,
      );
      const items = await result;
      if (items !== undefined) return items;
    }
    return [];
  };
}

export const completeAddress = createAddressCompletionClient();
