import { useTranslation } from 'react-i18next';
import type { Product } from '../../api/salesTypes';
import { DetailList } from '../../components/DetailList';
import { formatMoney, formatRate } from '../../lib/money';
import { variantLabel } from './orderLines';
import { ProductPrice } from './ProductPrice';
import { RetailerLink } from './ProductSupply';

/** Read-only view of a product (members without the update right). */
export function ProductDetails({
  product: p,
  categoryName,
}: {
  product: Product;
  categoryName?: string;
}) {
  const { t, i18n } = useTranslation();
  const lang = i18n.language;
  return (
    <div className="flex flex-col gap-6">
      <DetailList
        items={[
          { label: t('sales.products.fields.sku'), value: p.sku || '—' },
          { label: t('sales.products.fields.kind'), value: t(`sales.kinds.${p.kind}`) },
          { label: t('sales.products.fields.category_id'), value: categoryName ?? '—' },
          {
            label: t('sales.products.priceHT'),
            value: (
              <>
                <ProductPrice product={p} />
                {p.unit && ` / ${p.unit}`}
              </>
            ),
          },
          { label: t('sales.products.fields.vat'), value: formatRate(p.vat_rate_bp, lang) },
          {
            label: t('sales.products.fields.active'),
            value: t(p.active ? 'sales.products.active' : 'sales.products.inactive'),
          },
          ...Object.entries(p.attributes).map(([k, v]) => ({ label: k, value: v })),
          ...(p.supplier_url
            ? [
                {
                  label: t('sales.products.fields.supplier_url'),
                  value: <RetailerLink url={p.supplier_url} />,
                },
              ]
            : []),
          { label: t('sales.products.fields.description'), value: p.description || '—' },
        ]}
      />
      {p.variants.length > 0 && (
        <div>
          <h3 className="mb-2 font-semibold text-md text-primary">
            {t('sales.products.variants')}
          </h3>
          <ul className="flex flex-col gap-1 text-sm">
            {p.variants.map((v) => (
              <li key={v.sku} className={v.active ? 'text-primary' : 'text-quaternary'}>
                <code className="text-xs">{v.sku}</code> — {variantLabel(v)} :{' '}
                {formatMoney(v.price_cents, lang)}
              </li>
            ))}
          </ul>
        </div>
      )}
      {p.tasks.length > 0 && (
        <div>
          <h3 className="mb-2 font-semibold text-md text-primary">{t('sales.products.tasks')}</h3>
          <ul className="list-disc pl-5 text-sm">
            {p.tasks.map((task) => (
              <li key={task.name}>
                {task.name} — {t(`sales.taskModes.${task.mode}`)}
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}
