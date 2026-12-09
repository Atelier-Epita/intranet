import type {
  Promotion,
  PromotionInput,
  PromotionKind,
  PromotionScope,
  PromotionStacking,
} from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { isIsoDay } from '../../lib/dates';
import { centsToInput, parseMoney, parsePercent, percentToInput } from '../../lib/money';

const CODE_RE = /^[A-Z0-9][A-Z0-9_-]{1,39}$/;
const MAX_FIXED_CENTS = 100_000_000;

export interface PromotionValues {
  name: string;
  description: string;
  code: string;
  kind: PromotionKind;
  /** Percentage ("10") or euros ("5,00") depending on `kind`. */
  value: string;
  scope: PromotionScope;
  product_ids: string[];
  category_ids: string[];
  starts_on: string;
  ends_on: string;
  /** Euros ("50"). */
  min_order: string;
  stacking: PromotionStacking;
  active: boolean;
}

export function promotionValues(p?: Promotion, lang = 'fr'): PromotionValues {
  const kind = p?.kind ?? 'percent';
  return {
    name: p?.name ?? '',
    description: p?.description ?? '',
    code: p?.code ?? '',
    kind,
    value: p
      ? kind === 'percent'
        ? percentToInput(p.value, lang)
        : centsToInput(p.value, lang)
      : '',
    scope: p?.scope ?? 'order',
    product_ids: p?.product_ids ?? [],
    category_ids: p?.category_ids ?? [],
    starts_on: p?.starts_on ?? '',
    ends_on: p?.ends_on ?? '',
    min_order: p?.min_order_cents ? centsToInput(p.min_order_cents, lang) : '',
    stacking: p?.stacking ?? 'cumulative',
    active: p?.active ?? true,
  };
}

/** Converts the form state to an API input; `input` is undefined when a field is invalid. */
export function promotionInput(v: PromotionValues): {
  input?: PromotionInput;
  errors: FieldErrors;
} {
  const errors: FieldErrors = {};
  const name = v.name.trim();
  if (!name) errors.name = 'required';
  const code = v.code.trim().toUpperCase();
  if (code && !CODE_RE.test(code)) errors.code = 'code_format';

  let value: number | undefined;
  if (v.kind === 'percent') {
    value = parsePercent(v.value);
    if (value === undefined || value <= 0) errors.value = 'percent';
  } else {
    value = parseMoney(v.value);
    if (value === undefined || value <= 0 || value > MAX_FIXED_CENTS) errors.value = 'amount';
  }

  const min = v.min_order.trim() ? parseMoney(v.min_order) : 0;
  if (min === undefined) errors.min_order = 'amount';
  if (v.starts_on && !isIsoDay(v.starts_on)) errors.starts_on = 'date';
  if (v.ends_on && !isIsoDay(v.ends_on)) errors.ends_on = 'date';
  if (v.starts_on && v.ends_on && v.ends_on < v.starts_on) errors.ends_on = 'gtefield';
  if (v.scope === 'product' && v.product_ids.length === 0) errors.product_ids = 'required';
  if (v.scope === 'category' && v.category_ids.length === 0) errors.category_ids = 'required';
  if (Object.keys(errors).length > 0 || value === undefined || min === undefined) return { errors };
  return {
    errors,
    input: {
      name,
      description: v.description.trim(),
      code,
      kind: v.kind,
      value,
      scope: v.scope,
      product_ids: v.scope === 'product' ? v.product_ids : [],
      category_ids: v.scope === 'category' ? v.category_ids : [],
      starts_on: v.starts_on,
      ends_on: v.ends_on,
      min_order_cents: min,
      stacking: v.stacking,
      active: v.active,
    },
  };
}

/** Moves `id` in or out of a selection (product or category ids of a promotion). */
export function toggleId(ids: readonly string[], id: string, on: boolean): string[] {
  const rest = ids.filter((i) => i !== id);
  return on ? [...rest, id] : rest;
}
