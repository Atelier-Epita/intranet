import { Button } from '@ui/base/buttons/button';
import { LinkExternal01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { TextInput } from '../../components/form/fields';
import { bindFields } from '../../components/form/formValues';
import { Permissions as P } from '../../lib/permissions';
import { PartyPicker } from '../finance/pickers';
import type { ProductSectionProps } from './ProductSections';
import { InventoryItemPicker } from './pickers';
import { webUrl } from './productForm';
import { Section } from './rows';

/** Opens the page of the article at the retailer; nothing for an invalid address. */
export function RetailerLink({ url }: { url: string | undefined }) {
  const { t } = useTranslation();
  const href = webUrl(url ?? '');
  if (!href) return null;
  return (
    <Button
      className="self-start"
      size="sm"
      color="link-color"
      iconTrailing={LinkExternal01}
      href={href}
      target="_blank"
      rel="noopener noreferrer"
    >
      {t('sales.products.openRetailer', { site: new URL(href).hostname.replace(/^www\./, '') })}
    </Button>
  );
}

/** Where the article comes from: supplier, page at the retailer, stock item. */
export function ProductSupply({ v, set, errors }: ProductSectionProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const field = bindFields(v, set, errors);
  return (
    <Section title={t('sales.products.sourcing')}>
      <div className="grid gap-4 @md:grid-cols-2">
        {can(P.supplierRead) && (
          <PartyPicker
            party="suppliers"
            label={t('sales.products.fields.supplier_id')}
            {...field('supplier_id')}
          />
        )}
        {can(P.supplierRead) && (
          <TextInput
            label={t('sales.products.fields.supplier_ref')}
            maxLength={100}
            isDisabled={!v.supplier_id}
            {...field('supplier_ref')}
          />
        )}
        <div className="flex min-w-0 flex-col gap-2">
          <TextInput
            label={t('sales.products.fields.supplier_url')}
            type="url"
            inputMode="url"
            maxLength={2000}
            placeholder="https://"
            {...field('supplier_url')}
          />
          <RetailerLink url={v.supplier_url} />
        </div>
        {can(P.inventoryRead) && v.kind === 'good' && v.variants.length === 0 && (
          <InventoryItemPicker
            label={t('sales.products.fields.inventory_item_id')}
            {...field('inventory_item_id')}
          />
        )}
      </div>
    </Section>
  );
}
