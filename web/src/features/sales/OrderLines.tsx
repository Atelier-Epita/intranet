import { Button } from '@ui/base/buttons/button';
import { Plus, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { type Attribute, SOURCINGS, type Sourcing } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { SelectField, TextInput } from '../../components/form/fields';
import { formatMoney, formatRate, parseMoney, parsePercent, VAT_RATES } from '../../lib/money';
import { type LineValues, lineFromProduct, lineTotal, newLine, withVariant } from './orderForm';
import { useAttributeOptions } from './ProductSections';
import { ProductPicker } from './pickers';
import { useAllCategories, useProduct } from './queries';
import { rowEditor } from './rows';

interface LinesProps {
  lines: LineValues[];
  errors: FieldErrors;
  onChange: (lines: LineValues[]) => void;
}

/** Editable order lines: catalogue products (variants, attributes) or free lines. */
export function OrderLines({ lines, errors, onChange }: LinesProps) {
  const { t } = useTranslation();
  const rows = rowEditor(lines, onChange);
  return (
    <section className="flex flex-col gap-3" aria-label={t('sales.orders.lines')}>
      <div className="flex items-center justify-between gap-2">
        <h3 className="font-semibold text-md text-primary">{t('sales.orders.lines')}</h3>
        <Button size="sm" color="secondary" iconLeading={Plus} onPress={() => rows.add(newLine())}>
          {t('sales.orders.addLine')}
        </Button>
      </div>
      {lines.length === 0 && (
        <p className={errors.lines ? 'text-error-primary text-sm' : 'text-sm text-tertiary'}>
          {t('sales.orders.noLines')}
        </p>
      )}
      {errors.lines && errors.lines !== 'required' && (
        <p className="text-error-primary text-sm">
          {t(`validation.${errors.lines}`, { defaultValue: t('validation.invalid') })}
        </p>
      )}
      {lines.map((line, i) => (
        <LineRow
          key={line.key}
          index={i}
          line={line}
          errors={errors}
          onChange={(patch) => rows.update(i, patch)}
          onRemove={() => rows.remove(i)}
        />
      ))}
    </section>
  );
}

function LineRow({
  index,
  line,
  errors,
  onChange: patch,
  onRemove,
}: {
  index: number;
  line: LineValues;
  errors: FieldErrors;
  onChange: (patch: Partial<LineValues>) => void;
  onRemove: () => void;
}) {
  const { t, i18n } = useTranslation();
  const at = `lines[${index}].`;
  const p = useProduct(line.product_id);
  const categories = useAllCategories({
    enabled: Boolean(p?.category_id),
    staleTime: 5 * 60_000,
  });
  const schema =
    categories
      .find((c) => c.id === p?.category_id)
      ?.attributes.filter(
        (a) => !p?.variant_axes.includes(a.key) && !(a.key in (p?.attributes ?? {})),
      ) ?? [];
  const supplied = line.sourcing === 'customer_supplied';
  const price = parseMoney(line.price);
  const qty = Number(line.quantity);
  const total =
    price !== undefined && Number.isInteger(qty) && qty > 0
      ? lineTotal(qty, supplied ? 0 : price, parsePercent(line.discount) ?? 0)
      : undefined;

  return (
    <fieldset
      className="flex flex-col gap-3 rounded-xl bg-primary p-3 ring-1 ring-secondary"
      aria-label={t('sales.orders.lineN', { n: index + 1 })}
    >
      <div className="grid @md:grid-cols-2 gap-3">
        <ProductPicker
          bundles
          activeOnly
          aria-label={t('sales.orders.lineProduct', { n: index + 1 })}
          label={t('sales.orders.fields.product')}
          value={line.product_id}
          error={errors[`${at}product_id`]}
          hint={t('sales.orders.productHint')}
          onChange={(id, picked) =>
            patch(
              picked
                ? lineFromProduct(picked, line, i18n.language)
                : { product_id: id, variant_sku: '', attributes: {} },
            )
          }
        />
        <TextInput
          label={t('sales.orders.fields.description')}
          isRequired={!line.product_id}
          maxLength={1000}
          value={line.description}
          error={errors[`${at}description`]}
          onChange={(description) => patch({ description })}
        />
      </div>
      {p && p.variants.length > 0 && (
        <SelectField
          label={t('sales.orders.fields.variant')}
          isRequired
          value={line.variant_sku}
          error={errors[`${at}variant_sku`]}
          onChange={(sku) => patch(withVariant(p, line, sku, i18n.language))}
          options={p.variants
            .filter((v) => v.active || v.sku === line.variant_sku)
            .map((v) => ({
              id: v.sku,
              label: `${v.sku} — ${Object.values(v.values).join(' / ')}`,
            }))}
        />
      )}
      {schema.length > 0 && (
        <div className="grid @md:grid-cols-2 gap-3">
          {schema.map((a) => (
            <AttributeInput
              key={a.key}
              attribute={a}
              value={line.attributes[a.key] ?? ''}
              error={errors[`${at}attributes.${a.key}`]}
              onChange={(v) => patch({ attributes: { ...line.attributes, [a.key]: v } })}
            />
          ))}
        </div>
      )}
      <div className="grid @3xl:grid-cols-6 @lg:grid-cols-3 gap-3">
        <TextInput
          label={t('sales.orders.fields.quantity')}
          isRequired
          inputMode="numeric"
          value={line.quantity}
          error={errors[`${at}quantity`]}
          onChange={(quantity) => patch({ quantity })}
        />
        <TextInput
          label={t('sales.orders.fields.unit')}
          maxLength={16}
          value={line.unit}
          error={errors[`${at}unit`]}
          onChange={(unit) => patch({ unit })}
        />
        <TextInput
          label={t('sales.orders.fields.price')}
          isRequired={!line.product_id}
          inputMode="decimal"
          isDisabled={supplied}
          value={supplied ? '0' : line.price}
          error={errors[`${at}unit_price_cents`]}
          onChange={(price) => patch({ price })}
        />
        <SelectField
          label={t('sales.orders.fields.vat')}
          value={line.vat}
          error={errors[`${at}vat_rate_bp`]}
          onChange={(vat) => patch({ vat })}
          options={VAT_RATES.map((r) => ({ id: String(r), label: formatRate(r, i18n.language) }))}
        />
        <TextInput
          label={t('sales.orders.fields.discount')}
          inputMode="decimal"
          isDisabled={supplied}
          value={line.discount}
          error={errors[`${at}discount_bp`]}
          onChange={(discount) => patch({ discount })}
        />
        <SelectField
          label={t('sales.orders.fields.sourcing')}
          value={line.sourcing}
          error={errors[`${at}sourcing`]}
          onChange={(s) => patch({ sourcing: s as Sourcing })}
          options={SOURCINGS.map((s) => ({ id: s, label: t(`sales.orders.sourcings.${s}`) }))}
        />
      </div>
      <div className="flex items-center justify-between gap-2">
        <p className="text-sm text-tertiary tabular-nums">
          {total !== undefined &&
            t('sales.orders.lineTotal', { amount: formatMoney(total, i18n.language) })}
        </p>
        <Button
          size="sm"
          color="tertiary-destructive"
          iconLeading={Trash01}
          aria-label={t('sales.orders.removeLine', { n: index + 1 })}
          onPress={onRemove}
        >
          {t('common.delete')}
        </Button>
      </div>
    </fieldset>
  );
}

function AttributeInput({
  attribute: a,
  value,
  error,
  onChange,
}: {
  attribute: Attribute;
  value: string;
  error?: string;
  onChange: (value: string) => void;
}) {
  const options = useAttributeOptions(a);
  if (options) {
    return (
      <SelectField
        label={a.label}
        isRequired={a.required}
        value={value}
        error={error}
        onChange={onChange}
        options={options}
      />
    );
  }
  return (
    <TextInput
      label={a.label}
      isRequired={a.required}
      inputMode={a.type === 'number' ? 'decimal' : undefined}
      placeholder={a.type === 'date' ? 'AAAA-MM-JJ' : undefined}
      value={value}
      error={error}
      onChange={onChange}
    />
  );
}
