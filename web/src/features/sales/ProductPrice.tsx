import { useTranslation } from 'react-i18next';
import type { Product } from '../../api/salesTypes';
import { formatMoney } from '../../lib/money';
import { priceFrom } from './orderLines';

/** Sale price of an article ("from 17,61 €" when its variants have several). */
export function ProductPrice({ product }: { product: Product }) {
  const { t, i18n } = useTranslation();
  const { cents, several } = priceFrom(product);
  const price = formatMoney(cents, i18n.language);
  return several ? t('sales.products.priceFrom', { price }) : price;
}
