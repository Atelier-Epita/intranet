import { ApiError } from '../api/client';

/** Field errors (`field → code`) from a validation problem, or an empty map. */
export function serverFieldErrors(err: unknown): Record<string, string> {
  return err instanceof ApiError && err.problem.fields ? err.problem.fields : {};
}

/** Error code of a problem when it is not a plain validation error carried by the fields. */
export function problemCode(err: unknown): string | undefined {
  return err instanceof ApiError ? err.code : undefined;
}

/** Trims a string and returns undefined when empty (optional fields are omitted). */
export function optional(value: FormDataEntryValue | null | undefined): string | undefined {
  const s = typeof value === 'string' ? value.trim() : '';
  return s === '' ? undefined : s;
}

/** Trimmed string value of a form field ('' when missing). */
export function text(form: FormData, name: string): string {
  const value = form.get(name);
  return typeof value === 'string' ? value.trim() : '';
}

/** Mirrors the members service rules. */
export const PATTERNS = {
  phone: /^\+?[0-9 ().-]{6,24}$/,
  email: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
  site: /^[a-z0-9][a-z0-9_-]{0,63}$/,
  statusKey: /^[a-z][a-z0-9_]{1,31}$/,
  cidr: /^(?:\d{1,3}(?:\.\d{1,3}){3}\/(?:\d|[12]\d|3[0-2])|[0-9a-fA-F:]+\/(?:\d{1,2}|1[01]\d|12[0-8]))$/,
};

/** Returns the error code of a date-only value that must be in the past (or empty). */
export function pastDate(value: string): string | undefined {
  if (!value) return undefined;
  const d = new Date(`${value}T00:00:00Z`);
  if (Number.isNaN(d.getTime()) || d.getUTCFullYear() < 1900) return 'date';
  return d.getTime() < Date.now() ? undefined : 'date';
}

/** Removes undefined entries so that only set fields are sent. */
export function compact<T extends object>(obj: T): T {
  return Object.fromEntries(Object.entries(obj).filter(([, v]) => v !== undefined)) as T;
}
