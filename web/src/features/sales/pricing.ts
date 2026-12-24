import type { CategoryDefaults, PriceMode, PriceRule } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { centsToInput, parseMoney, percentToInput, vatOf } from '../../lib/money';

/** Highest percentage added to a cost, in basis points. */
const MAX_MARKUP = 1_000_000;

/** Price rule being edited: `value` is typed, in euros or as a percentage. */
export interface RuleValues {
  mode: PriceMode | '';
  value: string;
}

export const isComputed = (mode: PriceMode | '' | undefined) =>
  mode === 'amount' || mode === 'percent';

export function ruleValues(
  rule: PriceRule | undefined,
  fallback: PriceMode | '',
  lang = 'fr',
): RuleValues {
  const mode = rule?.mode || fallback;
  if (!rule || mode === 'inherit' || mode === '') return { mode, value: '' };
  const value =
    mode === 'percent' ? percentToInput(rule.value, lang) || '0' : centsToInput(rule.value, lang);
  return { mode, value };
}

/** Value of a rule in cents or basis points; undefined when it is not valid. */
export function parseRuleValue({ mode, value }: RuleValues): number | undefined {
  if (mode !== 'percent') return parseMoney(value);
  const bp = parseMoney(value.replace('%', ''));
  return bp !== undefined && bp <= MAX_MARKUP ? bp : undefined;
}

/** Rule to send; `at` is the prefix of its error keys. Without `typed`, a fixed rule has no value. */
export function ruleInput(
  v: RuleValues,
  at: string,
  errors: FieldErrors,
  { typed = true }: { typed?: boolean } = {},
): PriceRule {
  if (!isComputed(v.mode) && !(typed && v.mode === 'fixed')) return { mode: v.mode, value: 0 };
  const value = parseRuleValue(v);
  if (value === undefined) {
    const invalid = v.mode === 'percent' ? 'markup' : 'amount';
    errors[`${at}value`] = v.value.trim() ? invalid : 'required';
  }
  return { mode: v.mode, value: value ?? 0 };
}

/** Cost with the VAT that is not recovered. */
export const fullCost = (cost: number | undefined, vatBp: number) =>
  cost === undefined ? undefined : cost + vatOf(cost, vatBp);

function applyRule(rule: PriceRule | undefined, full: number | undefined): number | undefined {
  if (!rule || full === undefined || !isComputed(rule.mode)) return undefined;
  return full + (rule.mode === 'amount' ? rule.value : vatOf(full, rule.value));
}

export interface Priced {
  full?: number;
  price?: number;
}

interface PricingInput {
  /** Typed price of the article. */
  price?: number;
  cost?: number;
  costVat: number;
  rule: PriceRule;
  variants: readonly { cost?: number; rule: PriceRule; active: boolean }[];
}

/** Prices of an article and its variants while it is edited, as the server computes them. */
export function preview(
  p: PricingInput,
  category?: CategoryDefaults['pricing'],
): Priced & { variants: Priced[] } {
  const rule = p.rule.mode === 'inherit' ? category : p.rule;
  const full = fullCost(p.cost, p.costVat);
  const own = isComputed(rule?.mode) ? applyRule(rule, full) : p.price;
  const variants = p.variants.map((v): Priced => {
    const cost = v.cost === undefined ? full : fullCost(v.cost, p.costVat);
    if (v.rule.mode === 'fixed') return { full: cost, price: v.rule.value };
    const applied = v.rule.mode === 'inherit' ? rule : v.rule;
    return { full: cost, price: isComputed(applied?.mode) ? applyRule(applied, cost) : own };
  });
  const onSale = variants.flatMap((x, i) =>
    p.variants[i]?.active && x.price !== undefined ? [x.price] : [],
  );
  const lowest = isComputed(rule?.mode) && onSale.length > 0 ? Math.min(...onSale) : undefined;
  return { full, price: own ?? lowest, variants };
}
