/** Conversions between RFC 3339 instants and wall-clock values of an IANA time zone. */

const pad = (n: number) => String(n).padStart(2, '0');

/** Offset (minutes east of UTC) of `timeZone` at the instant `ms`. */
export function zoneOffsetMinutes(ms: number, timeZone: string): number {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone,
    timeZoneName: 'longOffset',
  }).formatToParts(new Date(ms));
  const name = parts.find((p) => p.type === 'timeZoneName')?.value ?? 'GMT';
  const m = /GMT([+-])(\d{2}):?(\d{2})?/.exec(name);
  if (!m) return 0;
  const sign = m[1] === '-' ? -1 : 1;
  return sign * (Number(m[2]) * 60 + Number(m[3] ?? 0));
}

function formatOffset(minutes: number): string {
  const sign = minutes < 0 ? '-' : '+';
  const abs = Math.abs(minutes);
  return `${sign}${pad(Math.floor(abs / 60))}:${pad(abs % 60)}`;
}

/**
 * Converts a wall-clock `YYYY-MM-DDTHH:mm` (or `YYYY-MM-DD`, midnight) of `timeZone` to an
 * RFC 3339 instant carrying the zone offset. Returns '' for an invalid value.
 */
export function zonedToIso(local: string, timeZone: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})(?:T(\d{2}):(\d{2}))?$/.exec(local);
  if (!m) return '';
  const [y, mo, d, h = '00', mi = '00'] = m.slice(1);
  const asUtc = Date.UTC(Number(y), Number(mo) - 1, Number(d), Number(h), Number(mi));
  if (Number.isNaN(asUtc)) return '';
  // Two passes settle the offset around DST transitions.
  let offset = zoneOffsetMinutes(asUtc, timeZone);
  offset = zoneOffsetMinutes(asUtc - offset * 60_000, timeZone);
  return `${y}-${mo}-${d}T${h}:${mi}:00${formatOffset(offset)}`;
}

/** Wall-clock `YYYY-MM-DDTHH:mm` of an instant in `timeZone` ('' when invalid). */
export function isoToZoned(iso: string | undefined, timeZone: string): string {
  const ms = iso ? Date.parse(iso) : Number.NaN;
  if (Number.isNaN(ms)) return '';
  const local = new Date(ms + zoneOffsetMinutes(ms, timeZone) * 60_000);
  return local.toISOString().slice(0, 16);
}

/** IANA time zones offered by the browser (falls back to the app zone). */
export function timeZones(): string[] {
  const intl = Intl as unknown as { supportedValuesOf?: (key: string) => string[] };
  const zones = intl.supportedValuesOf?.('timeZone') ?? [];
  return zones.includes('Europe/Paris') ? zones : ['Europe/Paris', ...zones];
}
