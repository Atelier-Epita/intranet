import { useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { getProduct, listCategories } from '../../api/sales';
import { type Attribute, SOURCINGS, type Sourcing } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { SelectField, TextInput } from '../../components/form/fields';
import { formatMoney, formatRate, parseMoney, parsePercent, VAT_RATES } from '../../lib/money';
import { salesKeys } from './access';
import { type LineValues, lineFromProduct, lineTotal, newLine, withVariant } from './orderForm';
import { ProductPicker } from './pickers';

interface LinesProps {
  lines: LineValues[];
  errors: FieldErrors;
  onChange: (lines: LineValues[]) => void;
}

/** Editable order lines: catalogue products (variants, attributes) or free lines. */
export function OrderLines({ lines, errors, onChange }: LinesProps) {
  const { t } = useTranslation();
  const set = (i: number, line: LineValues) => onChange(lines.map((l, j) => (j === i ? line : l)));
  return (
    <section className="flex flex-col gap-3" aria-label={t('sales.orders.lines')}>
      <div className="flex items-center justify-between gap-2">
        <h3 className="font-semibold text-md text-primary">{t('sales.orders.lines')}</h3>
        <Button
          size="sm"
          color="secondary"
          iconLeading={Plus}
          onPress={() => onChange([...lines, newLine()])}
        >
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
          onChange={(l) => set(i, l)}
          onRemove={() => onChange(lines.filter((_, j) => j !== i))}
        />
      ))}
    </section>
  );
}

function LineRow({
  index,
  line,
  errors,
  onChange,
  onRemove,
}: {
  index: number;
  line: LineValues;
  errors: FieldErrors;
  onChange: (line: LineValues) => void;
  onRemove: () => void;
}) {
  const { t, i18n } = useTranslation();
  const at = `lines[${index}].`;
  const product = useQuery({
    queryKey: salesKeys.product(line.product_id),
    queryFn: ({ signal }) => getProduct(line.product_id, signal),
    enabled: Boolean(line.product_id),
    staleTime: 5 * 60_000,
  });
  const categories = useQuery({
    queryKey: [...salesKeys.categories(), 'all'],
    queryFn: ({ signal }) => listCategories({ limit: 200 }, signal),
    enabled: Boolean(product.data?.category_id),
    staleTime: 5 * 60_000,
  });
  const p = product.data;
  const schema: Attribute[] =
    categories.data?.items
      .find((c) => c.id === p?.category_id)
      ?.attributes.filter(
        (a) => !p?.variant_axes.includes(a.key) && !(a.key in (p?.attributes ?? {})),
      ) ?? [];
  const patch = (next: Partial<LineValues>) => onChange({ ...line, ...next });
  const price = parseMoney(line.price);
  const qty = Number(line.quantity);
  const total =
    price !== undefined && Number.isInteger(qty) && qty > 0
      ? lineTotal(
          qty,
          line.sourcing === 'customer_supplied' ? 0 : price,
          parsePercent(line.discount) ?? 0,
        )
      : undefined;

  return (
    <fieldset
      className="flex flex-col gap-3 rounded-xl bg-primary p-3 ring-1 ring-secondary"
      aria-label={t('sales.orders.lineN', { n: index + 1 })}
    >
      <div className="grid gap-3 sm:grid-cols-2">
        <ProductPicker
          bundles
          activeOnly
          aria-label={t('sales.orders.lineProduct', { n: index + 1 })}
          label={t('sales.orders.fields.product')}
          value={line.product_id}
          error={errors[`${at}product_id`]}
          hint={t('sales.orders.productHint')}
          onChange={(id, picked) =>
            onChange(
              picked
                ? lineFromProduct(picked, line, i18n.language)
                : { ...line, product_id: id, product_name: '', variant_sku: '', attributes: {} },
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
          onChange={(sku) => onChange(withVariant(p, line, sku, i18n.language))}
          options={p.variants
            .filter((v) => v.active || v.sku === line.variant_sku)
            .map((v) => ({
              id: v.sku,
              label: `${v.sku} — ${Object.values(v.values).join(' / ')}`,
            }))}
        />
      )}
      {schema.length > 0 && (
        <div className="grid gap-3 sm:grid-cols-2">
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
      <div className="grid gap-3 sm:grid-cols-3 lg:grid-cols-6">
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
          isDisabled={line.sourcing === 'customer_supplied'}
          value={line.sourcing === 'customer_supplied' ? '0' : line.price}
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
          isDisabled={line.sourcing === 'customer_supplied'}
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
  const { t } = useTranslation();
  if (a.type === 'enum' || a.type === 'bool') {
    const options =
      a.type === 'bool'
        ? [
            { id: 'true', label: t('sales.yes') },
            { id: 'false', label: t('sales.no') },
          ]
        : (a.options ?? []).map((o) => ({ id: o, label: o }));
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
