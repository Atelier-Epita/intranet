import { Button } from '@ui/base/buttons/button';
import { Trash01 } from '@untitledui/icons';
import { useRef } from 'react';
import { useTranslation } from 'react-i18next';
import type { Attribute } from '../../api/salesTypes';
import type { FieldErrors } from '../../components/form/errors';
import { SelectField, TextInput } from '../../components/form/fields';
import { formatMoney } from '../../lib/money';
import { Callout } from '../finance/ui';
import { type LinePlace, optionsOf } from '../lines/lineOrder';
import { PersonalizationInputs } from '../lines/PersonalizationInputs';
import { type FileValue, isFilled } from '../lines/personalization';
import type { LineCatalogue } from '../lines/useLineCatalogue';
import { OrderLineAmounts } from './OrderLineAmounts';
import { OrderLineOptions } from './OrderLineOptions';
import { errorPath, type LineAmount, type LineValues, sourcingOf, withVariant } from './orderLines';
import { useAttributeOptions } from './ProductSections';
import { ProductPicker } from './pickers';
import { useEffectiveCategory, useProduct } from './queries';
import type { useArticleSwap } from './useArticleSwap';
import { VariantPicker, VariantPictures } from './VariantPicker';

/** What every line of the form shares. */
export interface LineEditing {
  lines: readonly LineValues[];
  places: ReadonlyMap<string, LinePlace<LineValues>>;
  amounts: ReadonlyMap<string, LineAmount>;
  catalogue: LineCatalogue;
  errors: FieldErrors;
  update: (key: string, patch: Partial<LineValues>) => void;
  /** Changes of article, with what they took off the lines. */
  articles: ReturnType<typeof useArticleSwap>;
  remove: (key: string) => void;
  /** Adds an option to a line. */
  add: (option: LineValues) => void;
  /** Gives the personalisation of a line to the others with the same article. */
  copyPersonalization: (line: LineValues) => void;
  files: readonly FileValue[];
  /** Omitted when the user could not attach files to the order. */
  attach?: (file: File) => FileValue;
}

/** Editor of a line, with its options inside. */
export function OrderLineCard({ line, editing }: { line: LineValues; editing: LineEditing }) {
  const { t, i18n } = useTranslation();
  const { places, amounts, catalogue, errors, lines } = editing;
  const lang = i18n.language;
  const place = places.get(line.key);
  const n = place?.number ?? '';
  const at = `${errorPath(place?.path ?? [])}.`;
  const isOption = line.parent !== undefined;
  const patch = (values: Partial<LineValues>) => editing.update(line.key, values);
  const product = useProduct(catalogue.allowed ? line.product_id : '');
  const effective = useEffectiveCategory(product?.category_id ?? '').data;
  const schema = (effective?.attributes ?? [])
    .filter(
      (a) => !product?.variant_axes.includes(a.key) && !(a.key in (product?.attributes ?? {})),
    )
    .map((a) => ({ ...a, options: product?.attribute_options?.[a.key] ?? a.options }));
  const sourcing = sourcingOf(line, effective?.defaults.sourcing);
  const amount = amounts.get(line.key);
  const hasOptions = optionsOf(lines, line.key).length > 0;
  const twins = line.product_id
    ? lines.filter((l) => l.key !== line.key && l.product_id === line.product_id).length
    : 0;

  return (
    <fieldset
      className={
        isOption
          ? 'border-secondary flex min-w-0 flex-col gap-3 border-l-2 pl-3 outline-hidden'
          : 'bg-primary ring-secondary flex min-w-0 flex-col gap-3 rounded-xl p-3 ring-1 outline-hidden'
      }
      aria-label={t('sales.orders.lineN', { n })}
      data-line={line.key}
      tabIndex={-1}
    >
      {isOption && (
        <div className="flex items-center justify-between gap-2">
          <p className="text-primary min-w-0 truncate text-sm font-semibold">
            {line.description || t('sales.orders.lineN', { n })}
          </p>
          <RemoveLine n={n} compact onRemove={() => editing.remove(line.key)} />
        </div>
      )}
      {!isOption && (
        <div className="grid gap-3 @md:grid-cols-2">
          {catalogue.allowed && (
            <ProductPicker
              bundles
              activeOnly
              aria-label={t('sales.orders.lineProduct', { n })}
              label={t('sales.orders.fields.product')}
              value={line.product_id}
              error={errors[`${at}product_id`]}
              hint={t('sales.orders.productHint')}
              onChange={(_, picked) => editing.articles.swap(line, picked, lang)}
            />
          )}
          <TextInput
            label={t('sales.orders.fields.description')}
            isRequired={!line.product_id}
            maxLength={1000}
            value={line.description}
            error={errors[`${at}description`]}
            onChange={(description) => patch({ description })}
          />
        </div>
      )}
      {!isOption && <SwapNotice line={line} articles={editing.articles} />}
      {isOption && errors[`${at}product_id`] && (
        <p role="alert" className="text-error-primary text-sm">
          {t(`validation.${errors[`${at}product_id`]}`, { defaultValue: t('validation.invalid') })}
        </p>
      )}
      {product && product.variants.length > 0 && (
        <VariantPicker
          product={product}
          schema={effective?.attributes ?? []}
          value={line.variant_sku}
          error={errors[`${at}variant_sku`]}
          onChange={(sku) => patch(withVariant(product, line, sku, lang))}
        />
      )}
      {product && <VariantPictures product={product} sku={line.variant_sku} />}
      {schema.length > 0 && (
        <div className="grid gap-3 @md:grid-cols-2">
          {schema.map((a) => (
            <LineAttribute
              key={a.key}
              attribute={a}
              value={line.attributes[a.key] ?? ''}
              error={errors[`${at}attributes.${a.key}`]}
              onChange={(v) => patch({ attributes: { ...line.attributes, [a.key]: v } })}
            />
          ))}
        </div>
      )}
      <PersonalizationInputs
        fields={catalogue.configurationOf(line.product_id)?.fields ?? []}
        values={line.personalization}
        onChange={(personalization) => patch({ personalization })}
        errors={errors}
        prefix={`${at}personalization.`}
        known={editing.files}
        attach={editing.attach}
        attachHint={t('sales.lines.attachRight')}
      />
      {twins > 0 && line.personalization.some(isFilled) && (
        <Button
          className="self-start text-left whitespace-normal"
          size="sm"
          color="link-color"
          onPress={() => editing.copyPersonalization(line)}
        >
          {t('sales.lines.copyToTwins', { count: twins })}
        </Button>
      )}
      <OrderLineAmounts
        line={line}
        at={at}
        errors={errors}
        sourcing={sourcing}
        total={isOption ? amount?.quantity : undefined}
        onChange={patch}
      />
      <OrderLineOptions line={line} at={at} editing={editing} />
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="text-tertiary text-sm tabular-nums">
          {amount && (
            <p>{t('sales.orders.lineTotal', { amount: formatMoney(amount.net, lang) })}</p>
          )}
          {amount && hasOptions && (
            <p className="text-primary font-medium">
              {t('sales.lines.withOptions', { amount: formatMoney(amount.total, lang) })}
            </p>
          )}
        </div>
        {!isOption && <RemoveLine n={n} onRemove={() => editing.remove(line.key)} />}
      </div>
    </fieldset>
  );
}

/** Says what a change of article took off the line, and puts it back. */
function SwapNotice({ line, articles }: { line: LineValues; articles: LineEditing['articles'] }) {
  const { t } = useTranslation();
  const lost = articles.lostBy(line.key);
  const box = useRef<HTMLDivElement>(null);
  // The buttons go away with the notice: the focus goes back to the line.
  const answer = (action: (key: string) => void) => () => {
    box.current?.closest<HTMLElement>('[data-line]')?.focus({ preventScroll: true });
    action(line.key);
  };
  return (
    // Always there: a live region has to exist before its text.
    <div ref={box} role="status" className="empty:hidden">
      {lost && (
        <Callout tone="warning">
          {lost.options.length > 0 && (
            <p>
              {t(line.product_id ? 'sales.lines.optionsRefused' : 'sales.lines.optionsRemoved', {
                count: lost.options.length,
                names: lost.options.join(', '),
              })}
            </p>
          )}
          {lost.personalization && <p>{t('sales.lines.personalizationCleared')}</p>}
          <div className="mt-2 flex flex-wrap gap-3">
            <Button size="sm" color="link-color" onPress={answer(articles.undo)}>
              {t('sales.lines.undoArticle')}
            </Button>
            <Button size="sm" color="link-gray" onPress={answer(articles.dismiss)}>
              {t('sales.lines.keepArticle')}
            </Button>
          </div>
        </Callout>
      )}
    </div>
  );
}

function RemoveLine({
  n,
  compact,
  onRemove,
}: {
  n: string;
  compact?: boolean;
  onRemove: () => void;
}) {
  const { t } = useTranslation();
  return (
    <Button
      size="sm"
      color="tertiary-destructive"
      iconLeading={Trash01}
      aria-label={t('sales.orders.removeLine', { n })}
      onPress={onRemove}
    >
      {compact ? undefined : t('common.delete')}
    </Button>
  );
}

function LineAttribute({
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
  const field = { label: a.label, isRequired: a.required, value, error, onChange };
  if (options) return <SelectField {...field} options={options} />;
  return (
    <TextInput
      {...field}
      inputMode={a.type === 'number' ? 'decimal' : undefined}
      placeholder={a.type === 'date' ? 'AAAA-MM-JJ' : undefined}
    />
  );
}
