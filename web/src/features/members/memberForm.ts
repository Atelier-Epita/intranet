import type { Member, MemberInput, MemberPatch, Pole } from '../../api/memberTypes';
import { PATTERNS, pastDate } from '../../lib/forms';

/** Which fields a member form edits. */
export type MemberFormMode = 'create' | 'admin' | 'self';

export interface MemberValues {
  first_name: string;
  last_name: string;
  display_name: string;
  pronouns: string;
  locale: '' | 'fr' | 'en';
  personal_email: string;
  phone: string;
  birth_date: string;
  poles: Pole[];
  site_ids: string[];
  status: string;
}

export const EMPTY_MEMBER: MemberValues = {
  first_name: '',
  last_name: '',
  display_name: '',
  pronouns: '',
  locale: '',
  personal_email: '',
  phone: '',
  birth_date: '',
  poles: [],
  site_ids: [],
  status: '',
};

/** Form values of an existing member (private fields when loaded). */
export function valuesOf(m: Member): MemberValues {
  return {
    first_name: m.first_name,
    last_name: m.last_name,
    display_name: m.display_name ?? '',
    pronouns: m.pronouns ?? '',
    locale: m.locale === 'en' || m.locale === 'fr' ? m.locale : '',
    personal_email: m.private?.personal_email ?? '',
    phone: m.private?.phone ?? '',
    birth_date: m.private?.birth_date ?? '',
    poles: m.poles ?? [],
    site_ids: m.site_ids ?? [],
    status: m.status,
  };
}

function nameError(v: string): string | undefined {
  const s = v.trim();
  if (!s) return 'required';
  return [...s].length > 64 ? 'max' : undefined;
}

/** Client-side validation mirroring `member.Input.Validate` / `Patch.Validate`. */
export function validateMember(v: MemberValues, mode: MemberFormMode): Record<string, string> {
  const errors: Record<string, string | undefined> = {
    personal_email:
      v.personal_email && !PATTERNS.email.test(v.personal_email.trim()) ? 'email' : undefined,
    phone: v.phone && !PATTERNS.phone.test(v.phone.trim()) ? 'phone' : undefined,
    birth_date: pastDate(v.birth_date),
    pronouns: [...v.pronouns].length > 32 ? 'max' : undefined,
    display_name: [...v.display_name].length > 64 ? 'max' : undefined,
  };
  if (mode !== 'self') {
    errors.first_name = nameError(v.first_name);
    errors.last_name = nameError(v.last_name);
  }
  return Object.fromEntries(Object.entries(errors).filter(([, e]) => e)) as Record<string, string>;
}

const blank = (s: string) => (s.trim() === '' ? undefined : s.trim());

export function toInput(v: MemberValues): MemberInput {
  return {
    first_name: v.first_name.trim(),
    last_name: v.last_name.trim(),
    display_name: blank(v.display_name),
    pronouns: blank(v.pronouns),
    locale: v.locale || undefined,
    personal_email: blank(v.personal_email),
    phone: blank(v.phone),
    birth_date: blank(v.birth_date),
    poles: v.poles,
    site_ids: v.site_ids,
    status: v.status || undefined,
  };
}

/**
 * Patch with the changed fields only; private fields are sent only when they were loaded
 * (an empty string clears a value).
 */
export function toPatch(
  v: MemberValues,
  initial: MemberValues,
  mode: MemberFormMode,
  privateLoaded: boolean,
): MemberPatch {
  const keys: (keyof MemberValues)[] = ['display_name', 'pronouns', 'locale'];
  if (privateLoaded) keys.push('personal_email', 'phone', 'birth_date');
  if (mode === 'admin') keys.push('first_name', 'last_name', 'poles', 'site_ids');
  const patch: Record<string, unknown> = {};
  for (const key of keys) {
    const value = v[key];
    if (JSON.stringify(value) !== JSON.stringify(initial[key])) {
      patch[key] = typeof value === 'string' ? value.trim() : value;
    }
  }
  return patch as MemberPatch;
}
