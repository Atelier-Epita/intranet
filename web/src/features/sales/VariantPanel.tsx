import { Button } from '@ui/base/buttons/button';
import { Plus, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import type { FieldErrors } from '../../components/form/errors';
import { TextInput, ToggleField } from '../../components/form/fields';
import { InventoryItemPicker } from './pickers';
import { RuleFields } from './RuleFields';
import type { VariantValues } from './variantForm';

/** Selected variants with their index on the article. */
export type Selected = readonly { index: number; variant: VariantValues }[];

/** Value shared by every variant; undefined when they differ. */
function shared<T>(selected: Selected, pick: (v: VariantValues) => T): T | undefined {
  const [first, ...others] = selected.map((s) => pick(s.variant));
  return others.every((x) => x === first) ? first : undefined;
}

/** Edits the selected combinations together: cost, price, sale; SKU and stock for a single one. */
export function VariantPanel({
  selected,
  missing,
  articleCost,
  errors,
  canLinkStock,
  onChange,
  onCreate,
  onRemove,
  onClose,
}: {
  selected: Selected;
  /** Selected combinations that do not exist. */
  missing: number;
  /** Cost used by the variants without their own. */
  articleCost: string;
  errors: FieldErrors;
  canLinkStock: boolean;
  onChange: (patch: Partial<VariantValues>) => void;
  onCreate: () => void;
  onRemove: () => void;
  onClose: () => void;
}) {
  const { t } = useTranslation();
  const several = t('sales.variants.several');
  const cost = shared(selected, (v) => v.cost);
  const mode = shared(selected, (v) => v.rule.mode);
  const value = shared(selected, (v) => v.rule.value);
  const active = shared(selected, (v) => v.active);
  const single = selected.length === 1 ? selected[0]?.variant : undefined;
  const errorOf = (key: string) =>
    selected.map((s) => errors[`variants[${s.index}].${key}`]).find(Boolean);
  const valuesError = selected
    .flatMap((s) =>
      Object.keys(errors).filter((key) => key.startsWith(`variants[${s.index}].values`)),
    )
    .map((key) => errors[key])[0];

  return (
    <fieldset
      className="bg-secondary m-0 flex min-w-0 flex-col gap-3 rounded-lg border-0 p-3"
      aria-label={t('sales.variants.selection')}
    >
      <div className="flex flex-wrap items-center gap-2">
        <p role="status" className="text-primary mr-auto text-sm font-medium">
          {t('sales.variants.selected', { count: selected.length + missing })}
        </p>
        {missing > 0 && (
          <Button size="sm" color="secondary" iconLeading={Plus} onPress={onCreate}>
            {t('sales.variants.create', { count: missing })}
          </Button>
        )}
        {selected.length > 0 && (
          <Button size="sm" color="tertiary-destructive" iconLeading={Trash01} onPress={onRemove}>
            {t('sales.variants.remove', { count: selected.length })}
          </Button>
        )}
        <Button size="sm" color="tertiary" onPress={onClose}>
          {t('sales.variants.unselect')}
        </Button>
      </div>
      {valuesError && (
        <p role="alert" className="text-error-primary text-sm">
          {t(`validation.${valuesError}` as 'validation.invalid', {
            defaultValue: t('validation.invalid'),
          })}
        </p>
      )}
      {selected.length > 0 && (
        <>
          <div className="grid gap-3 @md:grid-cols-2 @2xl:grid-cols-3">
            <TextInput
              label={t('sales.variants.cost')}
              inputMode="decimal"
              placeholder={cost === undefined ? several : articleCost}
              hint={t('sales.variants.costHint')}
              value={cost ?? ''}
              error={errorOf('cost_cents')}
              onChange={(next) => onChange({ cost: next })}
            />
            <RuleFields
              label={t('sales.variants.price')}
              rule={{ mode: mode ?? '', value: value ?? '' }}
              placeholder={several}
              valuePlaceholder={value === undefined ? several : undefined}
              modes={[
                { id: 'inherit', label: t('sales.pricing.modes.article') },
                { id: 'fixed', label: t('sales.pricing.modes.fixed') },
                { id: 'amount', label: t('sales.pricing.modes.amount') },
                { id: 'percent', label: t('sales.pricing.modes.percent') },
              ]}
              onChange={(rule) => onChange({ rule })}
              errors={{ mode: errorOf('pricing.mode'), value: errorOf('pricing.value') }}
            />
          </div>
          {single && (
            <div className="grid gap-3 @md:grid-cols-2">
              <TextInput
                label={t('sales.variants.sku')}
                maxLength={40}
                value={single.sku}
                error={errorOf('sku')}
                onChange={(sku) => onChange({ sku: sku.toUpperCase() })}
              />
              {canLinkStock && (
                <InventoryItemPicker
                  label={t('sales.products.fields.inventory_item_id')}
                  value={single.inventory_item_id}
                  error={errorOf('inventory_item_id')}
                  onChange={(id) => onChange({ inventory_item_id: id })}
                />
              )}
            </div>
          )}
          <ToggleField
            label={t('sales.products.fields.active')}
            hint={active === undefined ? several : undefined}
            checked={active ?? false}
            onChange={(on) => onChange({ active: on })}
          />
        </>
      )}
    </fieldset>
  );
}
