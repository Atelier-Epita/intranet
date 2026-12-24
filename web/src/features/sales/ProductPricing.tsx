import { useTranslation } from 'react-i18next';
import type { CategoryDefaults, PriceRule } from '../../api/salesTypes';
import { SelectField, TextInput } from '../../components/form/fields';
import { bindFields } from '../../components/form/formValues';
import { formatMoney, formatRate, parseMoney, VAT_RATES } from '../../lib/money';
import type { ProductSectionProps } from './ProductSections';
import { isComputed, parseRuleValue, preview, type RuleValues } from './pricing';
import type { ProductValues } from './productForm';
import { RuleFields } from './RuleFields';
import { Section } from './rows';

const ruleOf = (v: RuleValues): PriceRule => ({ mode: v.mode, value: parseRuleValue(v) ?? 0 });

/** Prices of the product being edited, as the server will compute them. */
export const previewOf = (v: ProductValues, category?: CategoryDefaults) =>
  preview(
    {
      price: parseMoney(v.price),
      cost: parseMoney(v.cost),
      costVat: Number(v.cost_vat),
      rule: ruleOf(v.rule),
      variants: v.variants.map((x) => ({
        cost: parseMoney(x.cost),
        rule: ruleOf(x.rule),
        active: x.active,
      })),
    },
    category?.pricing,
  );

/** Text of a rule adding to the cost ("cost + 50 %"). */
export function useRuleText() {
  const { t, i18n } = useTranslation();
  return (rule: PriceRule | undefined) => {
    if (!rule || !isComputed(rule.mode)) return undefined;
    const value =
      rule.mode === 'percent'
        ? formatRate(rule.value, i18n.language)
        : formatMoney(rule.value, i18n.language);
    return t('sales.pricing.costPlus', { value });
  };
}

/** Supplier cost, its VAT and the way the sale price is set. */
export function ProductPricing({
  v,
  set,
  errors,
  category,
}: ProductSectionProps & { category?: CategoryDefaults }) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  const ruleText = useRuleText();
  const field = bindFields(v, set, errors);
  const inherited = ruleText(category?.pricing);
  const prices = previewOf(v, category);
  const isFixed = v.rule.mode === 'fixed';
  return (
    <Section title={t('sales.pricing.title')} hint={t('sales.pricing.hint')}>
      <div className="grid @md:grid-cols-2 gap-4">
        <TextInput
          label={t('sales.products.fields.cost')}
          inputMode="decimal"
          hint={t('sales.products.costHint')}
          {...field('cost', 'cost_cents')}
        />
        <SelectField
          label={t('sales.pricing.costVat')}
          hint={t('sales.pricing.costVatHint')}
          {...field('cost_vat', 'cost_vat_rate_bp')}
          options={VAT_RATES.map((r) => ({
            id: String(r),
            label: r === 0 ? t('sales.pricing.noCostVat') : formatRate(r, lang),
          })).toReversed()}
        />
        <RuleFields
          label={t('sales.pricing.mode')}
          rule={isFixed ? { mode: 'fixed', value: v.price } : v.rule}
          modes={[
            { id: 'fixed', label: t('sales.pricing.modes.fixed') },
            { id: 'amount', label: t('sales.pricing.modes.amount') },
            { id: 'percent', label: t('sales.pricing.modes.percent') },
            ...(inherited || v.rule.mode === 'inherit'
              ? [
                  {
                    id: 'inherit' as const,
                    label: t('sales.pricing.modes.category', { rule: inherited ?? '—' }),
                  },
                ]
              : []),
          ]}
          onChange={(rule) => {
            if (rule.mode !== 'fixed') set({ rule });
            else set({ rule: { mode: 'fixed', value: '' }, ...(isFixed && { price: rule.value }) });
          }}
          errors={{
            mode: errors['pricing.mode'],
            value: isFixed ? errors.price_cents : errors['pricing.value'],
          }}
        />
        <SelectField
          label={t('sales.pricing.saleVat')}
          {...field('vat', 'vat_rate_bp')}
          options={VAT_RATES.map((r) => ({ id: String(r), label: formatRate(r, lang) }))}
        />
      </div>
      {(prices.full !== undefined || !isFixed) && (
        <p role="status" className="text-secondary text-sm tabular-nums">
          {prices.full !== undefined &&
            t('sales.pricing.fullCost', { amount: formatMoney(prices.full, lang) })}{' '}
          {!isFixed &&
            (prices.price === undefined
              ? t('sales.pricing.needsCost')
              : t('sales.pricing.salePrice', { amount: formatMoney(prices.price, lang) }))}
        </p>
      )}
    </Section>
  );
}
