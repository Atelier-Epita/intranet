/** Time zone of every site (Kremlin-Bicêtre and Strasbourg). */
export const APP_TIME_ZONE = 'Europe/Paris';

const DAY_MS = 86_400_000;

/** Returns the calendar date (YYYY-MM-DD) of `date` in the app time zone. */
export function isoDay(date: Date, timeZone = APP_TIME_ZONE): string {
  return new Intl.DateTimeFormat('en-CA', {
    timeZone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(date);
}

/** Adds `days` to a YYYY-MM-DD day. */
export function addDays(day: string, days: number): string {
  const d = new Date(`${day}T12:00:00Z`);
  return new Date(d.getTime() + days * DAY_MS).toISOString().slice(0, 10);
}

/** True for a valid YYYY-MM-DD string. */
export function isIsoDay(value: unknown): value is string {
  return (
    typeof value === 'string' &&
    /^\d{4}-\d{2}-\d{2}$/.test(value) &&
    !Number.isNaN(Date.parse(value))
  );
}

function offsetOf(day: string, timeZone: string): string {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone,
    timeZoneName: 'longOffset',
  }).formatToParts(new Date(`${day}T12:00:00Z`));
  const name = parts.find((p) => p.type === 'timeZoneName')?.value ?? 'GMT';
  return name === 'GMT' ? '+00:00' : name.replace('GMT', '');
}

/** Returns the ISO 8601 instant of midnight of `day` in the app time zone. */
export function startOfDayIso(day: string, timeZone = APP_TIME_ZONE): string {
  return `${day}T00:00:00${offsetOf(day, timeZone)}`;
}

/** Returns the `days` consecutive days starting at `from`. */
export function dayRange(from: string, days: number): string[] {
  return Array.from({ length: days }, (_, i) => addDays(from, i));
}

export function formatDay(day: string, locale: string): string {
  return new Intl.DateTimeFormat(locale, {
    timeZone: 'UTC',
    weekday: 'long',
    day: 'numeric',
    month: 'long',
  }).format(new Date(`${day}T12:00:00Z`));
}

export function formatTime(iso: string, locale: string, timeZone = APP_TIME_ZONE): string {
  return new Intl.DateTimeFormat(locale, {
    timeZone,
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(iso));
}

/** Formats an ISO instant as a short date and time in the app time zone. */
export function formatDateTime(
  iso: string | undefined,
  locale: string,
  timeZone = APP_TIME_ZONE,
): string {
  if (!iso) return '';
  return new Intl.DateTimeFormat(locale, {
    timeZone,
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(new Date(iso));
}

/** Formats a YYYY-MM-DD date (or the date part of an instant) as a medium date. */
export function formatDate(value: string | undefined, locale: string): string {
  if (!value) return '';
  const iso = /^\d{4}-\d{2}-\d{2}$/.test(value) ? `${value}T12:00:00Z` : value;
  return new Intl.DateTimeFormat(locale, {
    timeZone: value.length === 10 ? 'UTC' : APP_TIME_ZONE,
    dateStyle: 'medium',
  }).format(new Date(iso));
}
