import type { Variant } from '../../api/salesTypes';

/** Value of an axis offered when selling. */
export interface AxisChoice {
  value: string;
  /** Variant sold when it is picked; keeps as many of the other values as possible. */
  variant: Variant;
  /** It exists with the other values already chosen. */
  fits: boolean;
}

/** Variants that can be sold on a line: those on sale, and the one it already has. */
export const sellable = (variants: readonly Variant[], current: string) =>
  variants.filter((v) => v.active || v.sku === current);

/** Values of `axis`, each with the closest variant to `current`. */
export function axisChoices(
  variants: readonly Variant[],
  axes: readonly string[],
  axis: string,
  current: Variant | undefined,
): AxisChoice[] {
  const others = axes.filter((a) => a !== axis);
  // An earlier axis weighs more than the ones after it.
  const closeness = (v: Variant) =>
    others.reduce((n, a) => n * 2 + Number(v.values[a] === current?.values[a]), 0);
  const best = new Map<string, Variant>();
  for (const v of variants) {
    const value = v.values[axis] ?? '';
    const known = best.get(value);
    if (!known || closeness(v) > closeness(known)) best.set(value, v);
  }
  return [...best].map(([value, variant]) => ({
    value,
    variant,
    fits: !current || others.every((a) => variant.values[a] === current.values[a]),
  }));
}
