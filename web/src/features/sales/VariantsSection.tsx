import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { Attribute, CategoryDefaults } from '../../api/salesTypes';
import { CheckboxField } from '../../components/form/fields';
import { toggle } from '../../lib/toggle';
import { AxisValues } from './AxisValues';
import { previewOf } from './ProductPricing';
import type { ProductSectionProps } from './ProductSections';
import { AddButton, Section } from './rows';
import { type GridCell, VariantGrid } from './VariantGrid';
import { VariantPanel } from './VariantPanel';
import {
  addVariants,
  axesOf,
  axisValues,
  canBeAxis,
  combinations,
  comboKey,
  MAX_AXES,
  MAX_VARIANTS,
} from './variantForm';

/** Combinations sold (size and colour…): which ones exist, at which cost and price. */
export function VariantsSection({
  v,
  set,
  errors,
  schema,
  category,
  canLinkStock,
}: ProductSectionProps & {
  schema: readonly Attribute[];
  category?: CategoryDefaults;
  canLinkStock: boolean;
}) {
  const { t } = useTranslation();
  const [picked, setPicked] = useState<ReadonlySet<string>>(new Set());
  const candidates = schema.filter(canBeAxis);
  if (candidates.length === 0 || v.components.length > 0) return null;

  const axes = axesOf(v, schema);
  const valuesOf = (a: Attribute) => axisValues(v, a);
  const combos = new Map(combinations(axes, valuesOf).map((c) => [comboKey(axes, c), c]));
  const prices = previewOf(v, category).variants;
  const cells = new Map<string, GridCell>();
  const indexes = new Map<string, number>();
  v.variants.forEach((x, i) => {
    const key = comboKey(axes, x.values);
    indexes.set(key, i);
    cells.set(key, {
      ...prices[i],
      active: x.active,
      isOwn: x.cost !== '' || x.rule.mode !== 'inherit',
      hasError: Object.keys(errors).some((e) => e.startsWith(`variants[${i}].`)),
    });
  });
  // A value or an axis taken off also leaves the selection.
  const selection = [...picked].filter((key) => combos.has(key));
  const selected = selection.flatMap((key) => {
    const index = indexes.get(key);
    const variant = index === undefined ? undefined : v.variants[index];
    return index === undefined || !variant ? [] : [{ index, variant }];
  });
  const missing = selection.filter((key) => !indexes.has(key));
  const chosen = new Set(selected.map((s) => s.index));

  function onToggle(keys: readonly string[]) {
    const next = new Set(selection);
    const isOn = keys.every((key) => next.has(key));
    for (const key of keys) {
      if (isOn) next.delete(key);
      else next.add(key);
    }
    setPicked(next);
  }
  const create = (keys: readonly string[]) =>
    set({
      variants: addVariants(
        v,
        axes,
        keys.map((key) => combos.get(key) ?? {}),
      ),
    });
  const toFix = [...cells.values()].some((c) => c.hasError);

  return (
    <Section
      title={t('sales.products.variants')}
      hint={t('sales.variants.hint')}
      error={errors.variants}
    >
      <div className="flex flex-wrap items-center gap-4">
        <span className="font-medium text-secondary text-sm">{t('sales.variants.axes')}</span>
        {candidates.map((a) => (
          <CheckboxField
            key={a.key}
            label={a.label}
            checked={v.variant_axes.includes(a.key)}
            // The combinations would change meaning.
            isDisabled={
              v.variants.length > 0 || (!v.variant_axes.includes(a.key) && axes.length >= MAX_AXES)
            }
            error={errors[`variant_axes[${v.variant_axes.indexOf(a.key)}]`]}
            onChange={(on) => {
              setPicked(new Set());
              const keys = axes.map((x) => x.key);
              set({ variant_axes: toggle(keys, a.key, on), variants: [] });
            }}
          />
        ))}
        {v.variants.length > 0 && (
          <span className="text-sm text-tertiary">{t('sales.variants.axesLocked')}</span>
        )}
      </div>
      {axes.map((a) => (
        <AxisValues
          key={a.key}
          axis={a}
          values={valuesOf(a)}
          isOwn={a.type === 'enum' && v.options[a.key] !== undefined}
          onChange={(values, removed) =>
            set({
              options: { ...v.options, [a.key]: values },
              ...(removed !== undefined && {
                variants: v.variants.filter((x) => x.values[a.key] !== removed),
              }),
            })
          }
          onReset={() => {
            const { [a.key]: _, ...options } = v.options;
            set({ options });
          }}
        />
      ))}
      {combos.size > 0 && (
        <>
          <p className="text-sm text-tertiary">{t('sales.variants.gridHint')}</p>
          {v.variants.length === 0 && (
            <AddButton
              label={t('sales.variants.createAll', { count: combos.size })}
              isDisabled={combos.size > MAX_VARIANTS}
              onPress={() => create([...combos.keys()])}
            />
          )}
          {toFix && (
            <p role="alert" className="text-error-primary text-sm">
              {t('sales.variants.toFix')}
            </p>
          )}
          <VariantGrid
            axes={axes}
            valuesOf={valuesOf}
            cells={cells}
            selected={new Set(selection)}
            onToggle={onToggle}
          />
          {selection.length > 0 && (
            <VariantPanel
              selected={selected}
              missing={missing.length}
              articleCost={v.cost}
              errors={errors}
              canLinkStock={canLinkStock}
              onChange={(patch) =>
                set({
                  variants: v.variants.map((x, i) => (chosen.has(i) ? { ...x, ...patch } : x)),
                })
              }
              onCreate={() => create(missing)}
              onRemove={() => set({ variants: v.variants.filter((_, i) => !chosen.has(i)) })}
              onClose={() => setPicked(new Set())}
            />
          )}
        </>
      )}
    </Section>
  );
}
