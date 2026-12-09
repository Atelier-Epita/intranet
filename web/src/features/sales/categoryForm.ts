import type { AttributeType, Category, CategoryInput } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';

const KEY_RE = /^[a-z][a-z0-9_]{0,39}$/;
export const MAX_ATTRIBUTES = 30;

export interface AttributeValues {
  key: string;
  label: string;
  type: AttributeType;
  required: boolean;
  /** Enum options, one per line or comma-separated. */
  options: string;
}

export interface CategoryValues {
  name: string;
  description: string;
  attributes: AttributeValues[];
}

/** Suggests an attribute key from its label ("Taille du motif" → "taille_du_motif"). */
export function keyFromLabel(label: string): string {
  const key = label
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '_')
    .replace(/^[^a-z]+|_+$/g, '')
    .slice(0, 40);
  return key;
}

export function categoryValues(c?: Category): CategoryValues {
  return {
    name: c?.name ?? '',
    description: c?.description ?? '',
    attributes: (c?.attributes ?? []).map((a) => ({
      key: a.key,
      label: a.label,
      type: a.type,
      required: a.required,
      options: (a.options ?? []).join('\n'),
    })),
  };
}

function splitOptions(raw: string): string[] {
  return [
    ...new Set(
      raw
        .split(/[\n,]/)
        .map((o) => o.trim())
        .filter(Boolean),
    ),
  ];
}

/** Converts the form state to an API input; `input` is undefined when a field is invalid. */
export function categoryInput(v: CategoryValues): { input?: CategoryInput; errors: FieldErrors } {
  const errors: FieldErrors = {};
  if (!v.name.trim()) errors.name = 'required';
  if (v.attributes.length > MAX_ATTRIBUTES) errors.attributes = 'max';
  const keys = new Set<string>();
  const attributes = v.attributes.map((a, i) => {
    const at = `attributes[${i}].`;
    const key = a.key.trim();
    if (!KEY_RE.test(key)) errors[`${at}key`] = key ? 'attribute_key' : 'required';
    else if (keys.has(key)) errors[`${at}key`] = 'duplicate';
    keys.add(key);
    if (!a.label.trim()) errors[`${at}label`] = 'required';
    const options = a.type === 'enum' ? splitOptions(a.options) : [];
    if (a.type === 'enum' && options.length === 0) errors[`${at}options`] = 'required';
    return {
      key,
      label: a.label.trim(),
      type: a.type,
      required: a.required,
      ...(a.type === 'enum' ? { options } : {}),
    };
  });
  if (Object.keys(errors).length > 0) return { errors };
  return {
    errors,
    input: { name: v.name.trim(), description: v.description.trim(), attributes },
  };
}

/** Maps the attribute key format code to its specific message. */
export function categoryFieldErrors(errors: FieldErrors): FieldErrors {
  const out: FieldErrors = {};
  for (const [k, code] of Object.entries(errors)) {
    out[k] = code === 'format' && /^attributes\[\d+\]\.key$/.test(k) ? 'attribute_key' : code;
  }
  return out;
}
