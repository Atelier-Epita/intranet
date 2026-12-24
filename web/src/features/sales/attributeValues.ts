import type { Attribute } from '../../api/salesTypes';
import { isIsoDay } from '../../lib/dates';

export const SKU_RE = /^[A-Z0-9][A-Z0-9._-]{0,39}$/;
const NUMBER_RE = /^-?\d+(\.\d+)?$/;

/** Checks one attribute value as typed; returns a validation code or undefined. */
export function checkAttribute(a: Attribute, value: string): string | undefined {
  const v = value.trim();
  if (!v) return undefined;
  switch (a.type) {
    case 'number':
      return NUMBER_RE.test(v.replace(',', '.')) ? undefined : 'attr_number';
    case 'date':
      return isIsoDay(v) ? undefined : 'attr_date';
    case 'bool':
      return v === 'true' || v === 'false' ? undefined : 'attr_bool';
    case 'enum':
      return a.options?.includes(v) ? undefined : 'oneof';
    default:
      return v.length > 200 ? 'max' : undefined;
  }
}

/** Normalised attribute value sent to the API (decimal point for numbers). */
function attributeValue(a: Attribute | undefined, value: string): string {
  const v = value.trim();
  return a?.type === 'number' ? v.replace(',', '.') : v;
}

/** Filled values of the attributes of `schema` accepted by `keep`. */
export function cleanAttributes(
  values: Record<string, string>,
  schema: readonly Attribute[],
  keep: (key: string) => boolean,
): Record<string, string> {
  const out: Record<string, string> = {};
  for (const [k, raw] of Object.entries(values)) {
    const a = schema.find((s) => s.key === k);
    const v = attributeValue(a, raw);
    if (v && a && keep(k)) out[k] = v;
  }
  return out;
}
