import { useTranslation } from 'react-i18next';
import { getParty, listParties } from '../../api/finance';
import { getPurchase, listPurchases } from '../../api/financeOps';
import type { Purchase } from '../../api/financeOpsTypes';
import type { Party, PartyRole } from '../../api/financeTypes';
import { getItem, listItems } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import type { DirectoryEntry } from '../../api/memberTypes';
import { ClearablePicker, type PickerProps } from '../../components/form/ClearablePicker';
import { directoryPicker } from '../members/queries';
import { financeKeys } from './queries';

/** Customer or supplier search-as-you-type picker. */
export function PartyPicker({ party: role, ...props }: PickerProps<Party> & { party: PartyRole }) {
  const { t } = useTranslation();
  return (
    <ClearablePicker<Party>
      {...props}
      resolve={(id, signal) => getParty(role, id, signal)}
      resolveKey={financeKeys.detail(role, props.value)}
      search={async (q, signal) => (await listParties(role, { q, limit: 10 }, signal)).items}
      queryKey={[...financeKeys.list(role), 'picker']}
      getLabel={(p) => p.name}
      getDescription={(p) => p.account_code}
      placeholder={t('finance.parties.picker.placeholder')}
      clearLabel={t('finance.parties.picker.clear')}
    />
  );
}

/** Optional link of a customer to a member, searched in the members directory. */
export function UserLinkPicker(props: PickerProps<DirectoryEntry>) {
  const { t } = useTranslation();
  return (
    <ClearablePicker<DirectoryEntry>
      {...directoryPicker(props.value)}
      {...props}
      label={props.label ?? t('finance.parties.userLink')}
      hint={props.hint ?? t('finance.parties.userLinkHint')}
      placeholder={t('finance.parties.searchMember')}
      clearLabel={t('finance.parties.unlink')}
    />
  );
}

/** Optional link of a purchase line to an inventory consumable (stock added on receipt). */
export function StockItemPicker({
  site,
  line,
  onChange,
  ...props
}: Omit<PickerProps, 'onChange'> & {
  site?: string;
  /** Line number, for the accessible name. */
  line: number;
  onChange: (id: string, name?: string, unit?: string) => void;
}) {
  const { t } = useTranslation();
  return (
    <ClearablePicker<Item>
      {...props}
      aria-label={t('finance.purchases.itemSearch', { n: line })}
      onChange={(id, item) => onChange(id, item?.name, item?.unit)}
      resolve={getItem}
      resolveKey={['inventory', 'detail', props.value]}
      search={async (q, signal) =>
        (await listItems({ q, site, kind: 'consumable', sort: 'recent_usage', limit: 8 }, signal))
          .items
      }
      queryKey={['inventory', 'list', 'finance-picker', site]}
      getLabel={(i) => i.name}
      getDescription={(i) => i.short_code}
      placeholder={t('finance.purchases.itemPlaceholder')}
      clearLabel={t('finance.purchases.unlinkItem', { n: line })}
    />
  );
}

/** Purchase request search-as-you-type picker (title, supplier invoice reference, supplier). */
export function PurchasePicker(props: PickerProps<Purchase>) {
  const { t } = useTranslation();
  return (
    <ClearablePicker<Purchase>
      {...props}
      resolve={getPurchase}
      resolveKey={['hovercard-free', 'purchase', props.value]}
      search={async (q, signal) => (await listPurchases({ q, limit: 10 }, signal)).items}
      queryKey={['finance', 'purchases', 'picker']}
      getLabel={(p) => p.title}
      getDescription={(p) => t(`finance.statuses.purchase.${p.status}`)}
      placeholder={t('finance.purchases.pickerPlaceholder')}
      clearLabel={t('finance.purchases.pickerClear')}
    />
  );
}
