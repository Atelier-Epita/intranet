import { useTranslation } from 'react-i18next';
import { SOURCINGS, type Sourcing } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { SelectField, TextInput } from '../../components/form/fields';
import { UnitField } from '../../components/form/UnitField';
import { formatRate, VAT_RATES } from '../../lib/money';
import { Fold } from './Fold';
import type { LineValues } from './orderLines';

export interface OrderLineAmountsProps {
  line: LineValues;
  /** Prefix of its field errors. */
  at: string;
  errors: FieldErrors;
  sourcing: Sourcing;
  /** Units of an option for the whole order. */
  total?: number;
  onChange: (patch: Partial<LineValues>) => void;
}

/** Quantity, price, VAT, discount and sourcing; an option folds everything but its quantity. */
export function OrderLineAmounts(props: OrderLineAmountsProps) {
  const { line, at, errors, sourcing, total, onChange: patch } = props;
  const { t, i18n } = useTranslation();
  const supplied = sourcing === 'customer_supplied';
  const isOption = line.parent !== undefined;
  const quantity = (
    <TextInput
      label={t(isOption ? 'sales.lines.perUnit' : 'sales.orders.fields.quantity')}
      isRequired
      inputMode="numeric"
      value={line.quantity}
      error={errors[`${at}quantity`]}
      hint={total === undefined ? undefined : t('sales.lines.inTotal', { count: total })}
      onChange={(q) => patch({ quantity: q })}
    />
  );
  const others = (
    <>
      <UnitField
        label={t('sales.orders.fields.unit')}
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
        value={sourcing}
        error={errors[`${at}sourcing`]}
        onChange={(s) => patch({ sourcing: s as Sourcing })}
        options={SOURCINGS.map((s) => ({ id: s, label: t(`sales.orders.sourcings.${s}`) }))}
      />
    </>
  );
  if (!isOption) {
    return (
      <div className="grid grid-cols-2 gap-3 @lg:grid-cols-3 @3xl:grid-cols-6">
        {quantity}
        {others}
      </div>
    );
  }
  const folded = [
    'description',
    'unit',
    'unit_price_cents',
    'vat_rate_bp',
    'discount_bp',
    'sourcing',
  ];
  return (
    <>
      <div className="@md:w-1/2">{quantity}</div>
      <Fold
        title={t('sales.lines.pricing')}
        defaultOpen={false}
        hasErrors={folded.some((key) => errors[`${at}${key}`])}
      >
        <TextInput
          label={t('sales.orders.fields.description')}
          maxLength={1000}
          value={line.description}
          error={errors[`${at}description`]}
          onChange={(description) => patch({ description })}
        />
        <div className="grid grid-cols-2 gap-3 @lg:grid-cols-3">{others}</div>
      </Fold>
    </>
  );
}
