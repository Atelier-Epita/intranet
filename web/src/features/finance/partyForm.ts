import type { Party, PartyInput, PartyKind } from '../../api/financeTypes';
import { PATTERNS } from '../../lib/forms';
import { opt } from './lineRows';

/** Address of the French e-invoicing directory: a SIREN, alone or with a suffix. */
export const ELECTRONIC_ADDRESS = /^\d{9}(_[A-Za-z0-9_.-]{1,100})?$/;

/** Form values of a party (empty form when undefined). */
export function partyValues(p?: Party) {
  return {
    kind: p?.kind ?? ('company' as PartyKind),
    name: p?.name ?? '',
    siren: p?.siren ?? '',
    siret: p?.siret ?? '',
    vat_number: p?.vat_number ?? '',
    electronic_address: p?.electronic_address ?? '',
    line1: p?.address?.line1 ?? '',
    line2: p?.address?.line2 ?? '',
    postal_code: p?.address?.postal_code ?? '',
    city: p?.address?.city ?? '',
    country: p?.address?.country || 'FR',
    emails: (p?.emails ?? []).join(', '),
    phone: p?.phone ?? '',
    user_id: p?.user_id ?? '',
    payment_terms_days: p?.payment_terms_days === undefined ? '' : String(p.payment_terms_days),
    notes: p?.notes ?? '',
  };
}

export type PartyValues = ReturnType<typeof partyValues>;

/** Splits a comma / semicolon / space separated e-mail list. */
export function splitEmails(value: string): string[] {
  return value.split(/[\s,;]+/).filter(Boolean);
}

/** Validates the values (mirrors the finance service rules) and builds the input. */
export function partyInput(v: PartyValues): { input?: PartyInput; errors: Record<string, string> } {
  const errors: Record<string, string> = {};
  const emails = splitEmails(v.emails);
  const siren = v.siren.replace(/\s/g, '');
  const siret = v.siret.replace(/\s/g, '');
  const address = v.kind === 'individual' ? '' : v.electronic_address.trim();
  const terms = v.payment_terms_days.trim();
  if (!v.name.trim()) errors.name = 'required';
  else if (v.name.trim().length > 200) errors.name = 'max';
  if (siren && !/^\d{9}$/.test(siren)) errors.siren = 'siren';
  if (siret && !/^\d{14}$/.test(siret)) errors.siret = 'siret';
  if (address && (!ELECTRONIC_ADDRESS.test(address) || !address.startsWith(siren))) {
    errors.electronic_address = 'electronic_address';
  }
  if (emails.length > 5) errors.emails = 'emails_count';
  else if (emails.some((e) => !PATTERNS.email.test(e))) errors.emails = 'email';
  if (v.phone.trim() && !PATTERNS.phone.test(v.phone.trim())) errors.phone = 'phone';
  if (terms && (!/^\d+$/.test(terms) || Number(terms) > 60)) errors.payment_terms_days = 'terms';
  if (v.country.trim() && !/^[A-Za-z]{2}$/.test(v.country.trim())) errors.country = 'country';
  if (Object.keys(errors).length > 0) return { errors };
  const postal = {
    line1: opt(v.line1),
    line2: opt(v.line2),
    postal_code: opt(v.postal_code),
    city: opt(v.city),
    country: opt(v.country.toUpperCase()),
  };
  return {
    errors,
    input: {
      kind: v.kind,
      name: v.name.trim(),
      siren: opt(siren),
      siret: opt(siret),
      vat_number: opt(v.vat_number.replace(/\s/g, '').toUpperCase()),
      electronic_address: opt(address),
      address: postal,
      emails,
      phone: opt(v.phone),
      user_id: opt(v.user_id),
      payment_terms_days: terms ? Number(terms) : undefined,
      notes: opt(v.notes),
    },
  };
}
