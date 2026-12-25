import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { listAssets } from '../../api/sales';
import type { Attribute, Product } from '../../api/salesTypes';
import { useSession } from '../../app/SessionContext';
import { SelectField } from '../../components/form/fields';
import { FileImage } from '../../components/PhotoGallery';
import { formatMoney } from '../../lib/money';
import { Permissions as P } from '../../lib/permissions';
import { salesKeys } from './access';
import { axisChoices, sellable } from './variantChoice';

/** Name of an axis, its key while the settings of the category are not known. */
const axisLabel = (schema: readonly Attribute[], key: string) =>
  schema.find((a) => a.key === key)?.label ?? key;

/**
 * Choice of a variant, one list per axis. A value that does not exist with the others says so, and
 * picking it moves to the closest combination sold.
 */
export function VariantPicker({
  product,
  schema,
  value,
  error,
  onChange,
}: {
  product: Product;
  schema: readonly Attribute[];
  /** SKU of the variant. */
  value: string;
  error?: string;
  onChange: (sku: string) => void;
}) {
  const { t, i18n } = useTranslation();
  const variants = sellable(product.variants, value);
  const current = product.variants.find((v) => v.sku === value);
  const axes = product.variant_axes;
  return (
    <div className="grid gap-3 @md:grid-cols-2">
      {axes.map((axis, i) => {
        const others = axes
          .filter((a) => a !== axis)
          .map((a) => current?.values[a])
          .filter(Boolean);
        return (
          <SelectField
            key={axis}
            label={axisLabel(schema, axis)}
            isRequired
            value={current?.values[axis] ?? ''}
            error={i === 0 ? error : undefined}
            onChange={(picked) => {
              const choice = axisChoices(variants, axes, axis, current).find(
                (c) => c.value === picked,
              );
              if (choice) onChange(choice.variant.sku);
            }}
            options={axisChoices(variants, axes, axis, current).map((c) => ({
              id: c.value,
              label: c.value,
              supportingText: c.fits
                ? formatMoney(c.variant.price_cents, i18n.language)
                : t('sales.variants.notWith', { values: others.join(' / ') }),
            }))}
          />
        );
      })}
    </div>
  );
}

/** Pictures of the article matching the chosen variant. */
export function VariantPictures({ product, sku }: { product: Product; sku: string }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const assets = useQuery({
    queryKey: [...salesKeys.assets(product.id), 'pictures'],
    queryFn: ({ signal }) => listAssets(product.id, { limit: 100 }, signal),
    enabled: can(P.salesAssetRead),
    staleTime: 5 * 60_000,
    retry: false,
  });
  const values = product.variants.find((v) => v.sku === sku)?.values ?? {};
  const shown = (assets.data?.items ?? []).filter(
    (a) =>
      a.role === 'reference' && Object.entries(a.values ?? {}).every(([k, x]) => values[k] === x),
  );
  if (shown.length === 0) return null;
  return (
    <ul className="flex flex-wrap gap-2" aria-label={t('sales.variants.pictures')}>
      {shown.map((a) => (
        <li key={a.id} className="w-20">
          <FileImage fileId={a.file_id} alt={a.name} />
        </li>
      ))}
    </ul>
  );
}
