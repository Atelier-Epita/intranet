import type { TFunction } from 'i18next';
import { addDays, formatDate, isoDay } from '../../lib/dates';
import { zonedToIso } from '../../lib/zonedTime';

export type Freq = 'none' | 'daily' | 'weekly' | 'monthly' | 'custom';
export const FREQS: readonly Freq[] = ['none', 'daily', 'weekly', 'monthly', 'custom'];

export const WEEKDAYS = ['MO', 'TU', 'WE', 'TH', 'FR', 'SA', 'SU'] as const;
export type Weekday = (typeof WEEKDAYS)[number];

export type RecurrenceEnd = 'never' | 'until' | 'count';

/** Editable recurrence (strings as typed). */
export interface RecurrenceValues {
  freq: Freq;
  interval: string;
  byDay: Weekday[];
  end: RecurrenceEnd;
  /** Last day (YYYY-MM-DD, inclusive) in the event time zone. */
  until: string;
  count: string;
  /** Raw RRULE kept for rules the editor does not model. */
  custom: string;
  /** Excluded occurrence starts (RFC 3339). */
  exdates: string[];
}

export const NO_RECURRENCE: RecurrenceValues = {
  freq: 'none',
  interval: '1',
  byDay: [],
  end: 'never',
  until: '',
  count: '',
  custom: '',
  exdates: [],
};

const SIMPLE_FREQS: Record<string, Freq> = { DAILY: 'daily', WEEKLY: 'weekly', MONTHLY: 'monthly' };
const SUPPORTED_PARTS = new Set(['FREQ', 'INTERVAL', 'BYDAY', 'UNTIL', 'COUNT', 'WKST']);

function parseParts(rrule: string): Map<string, string> {
  const parts = new Map<string, string>();
  for (const part of rrule.replace(/^RRULE:/i, '').split(';')) {
    const [key, value] = part.split('=');
    if (key && value !== undefined) parts.set(key.toUpperCase(), value.toUpperCase());
  }
  return parts;
}

/** Day (YYYY-MM-DD) of an RRULE UNTIL value (`YYYYMMDD` or `YYYYMMDDTHHMMSSZ`). */
export function untilDay(value: string, timeZone: string): string {
  const m = /^(\d{4})(\d{2})(\d{2})(?:T(\d{2})(\d{2})(\d{2})(Z?))?$/.exec(value);
  if (!m) return '';
  const day = `${m[1]}-${m[2]}-${m[3]}`;
  if (!m[4]) return day;
  const iso = `${day}T${m[4]}:${m[5]}:${m[6]}${m[7] ? 'Z' : ''}`;
  return isoDay(new Date(iso), timeZone);
}

/** Parses an RRULE into editor values; unsupported rules are kept as `custom`. */
export function parseRecurrence(
  rrule: string | undefined,
  exdates: string[] | undefined,
  timeZone: string,
): RecurrenceValues {
  const base = { ...NO_RECURRENCE, exdates: exdates ?? [] };
  if (!rrule?.trim()) return base;
  const parts = parseParts(rrule);
  const freq = SIMPLE_FREQS[parts.get('FREQ') ?? ''];
  const byDay = (parts.get('BYDAY') ?? '').split(',').filter(Boolean);
  const simpleDays = byDay.every((d) => (WEEKDAYS as readonly string[]).includes(d));
  const supported = [...parts.keys()].every((k) => SUPPORTED_PARTS.has(k));
  if (!freq || !supported || !simpleDays || (byDay.length > 0 && freq !== 'weekly')) {
    return { ...base, freq: 'custom', custom: rrule.trim() };
  }
  const until = parts.get('UNTIL');
  const count = parts.get('COUNT');
  return {
    ...base,
    freq,
    interval: parts.get('INTERVAL') ?? '1',
    byDay: byDay as Weekday[],
    end: until ? 'until' : count ? 'count' : 'never',
    until: until ? untilDay(until, timeZone) : '',
    count: count ?? '',
  };
}

/** UTC UNTIL value matching the end of `day` in `timeZone`. */
function untilValue(day: string, timeZone: string): string {
  const next = Date.parse(zonedToIso(addDays(day, 1), timeZone));
  return `${new Date(next - 1000).toISOString().slice(0, 19).replace(/[-:]/g, '')}Z`;
}

/** Builds the RRULE of editor values ('' when the event does not repeat). */
export function buildRrule(v: RecurrenceValues, timeZone: string): string {
  if (v.freq === 'none') return '';
  if (v.freq === 'custom') return v.custom.trim().replace(/^RRULE:/i, '');
  const parts = [`FREQ=${v.freq.toUpperCase()}`];
  const interval = Number(v.interval);
  if (Number.isInteger(interval) && interval > 1) parts.push(`INTERVAL=${interval}`);
  if (v.freq === 'weekly' && v.byDay.length > 0) {
    const days = WEEKDAYS.filter((d) => v.byDay.includes(d));
    parts.push(`BYDAY=${days.join(',')}`);
  }
  if (v.end === 'until' && v.until) parts.push(`UNTIL=${untilValue(v.until, timeZone)}`);
  if (v.end === 'count' && v.count) parts.push(`COUNT=${Number(v.count)}`);
  return parts.join(';');
}

/** Validation codes of the recurrence fields, keyed by field. */
export function validateRecurrence(v: RecurrenceValues, startDay: string): Record<string, string> {
  const errors: Record<string, string> = {};
  if (v.freq === 'none') return errors;
  if (v.freq === 'custom') {
    if (!/^FREQ=[A-Z]+/i.test(v.custom.trim().replace(/^RRULE:/i, ''))) errors.custom = 'invalid';
    return errors;
  }
  const interval = Number(v.interval);
  if (!Number.isInteger(interval) || interval < 1 || interval > 365) errors.interval = 'invalid';
  if (v.end === 'until' && (!v.until || (startDay && v.until < startDay))) errors.until = 'invalid';
  const count = Number(v.count);
  if (v.end === 'count' && (!Number.isInteger(count) || count < 1 || count > 1000)) {
    errors.count = 'invalid';
  }
  return errors;
}

/** Localised name of a weekday code. */
export function weekdayName(day: Weekday, locale: string, width: 'long' | 'short' = 'long') {
  // 2024-01-01 is a Monday.
  const date = new Date(Date.UTC(2024, 0, 1 + WEEKDAYS.indexOf(day), 12));
  return new Intl.DateTimeFormat(locale, { weekday: width, timeZone: 'UTC' }).format(date);
}

/** Human summary of a recurrence, e.g. "Toutes les 2 semaines le mardi, 10 fois". */
export function recurrenceSummary(v: RecurrenceValues, t: TFunction, locale: string): string {
  if (v.freq === 'none') return t('eventsApp.recurrence.summary.none');
  if (v.freq === 'custom') return t('eventsApp.recurrence.summary.custom', { rule: v.custom });
  const count = Math.max(1, Number(v.interval) || 1);
  const parts = [t(`eventsApp.recurrence.summary.${v.freq}`, { count })];
  if (v.freq === 'weekly' && v.byDay.length > 0) {
    const names = WEEKDAYS.filter((d) => v.byDay.includes(d)).map((d) => weekdayName(d, locale));
    const days = new Intl.ListFormat(locale, { type: 'conjunction' }).format(names);
    parts.push(t('eventsApp.recurrence.summary.onDays', { days }));
  }
  const main = parts.join(' ');
  if (v.end === 'until' && v.until) {
    const date = formatDate(v.until, locale);
    return `${main}, ${t('eventsApp.recurrence.summary.until', { date })}`;
  }
  if (v.end === 'count' && v.count) {
    return `${main}, ${t('eventsApp.recurrence.summary.count', { count: Number(v.count) })}`;
  }
  return main;
}
