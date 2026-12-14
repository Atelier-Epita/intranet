import { useQuery } from '@tanstack/react-query';
import { ButtonUtility } from '@ui/base/buttons/button-utility';
import { cx } from '@ui/utils/cx';
import { XClose } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getParty, listParties } from '../../api/finance';
import { getPurchase, listPurchases } from '../../api/financeOps';
import type { Purchase } from '../../api/financeOpsTypes';
import type { Party, PartyRole } from '../../api/financeTypes';
import { getItem, listItems } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { listDirectory } from '../../api/members';
import type { DirectoryEntry } from '../../api/memberTypes';
import { AsyncPicker } from '../../components/form/AsyncPicker';
import { memberKeys } from '../members/queries';
import { financeKeys } from './queries';

interface Base {
  value: string;
  label?: string;
  'aria-label'?: string;
  error?: string;
  hint?: string;
  isDisabled?: boolean;
  className?: string;
}

export interface ClearableProps<T> extends Base {
  onChange: (id: string, item?: T) => void;
  /** Label of the current value once resolved. */
  resolved?: string;
  search: (q: string, signal: AbortSignal) => Promise<T[]>;
  queryKey: readonly unknown[];
  getLabel: (item: T) => string;
  getDescription?: (item: T) => string | undefined;
  placeholder: string;
  clearLabel: string;
}

/** AsyncPicker with a clear button and a label remembered from the last pick. */
export function ClearablePicker<T extends { id: string }>(props: ClearableProps<T>) {
  const { value, onChange, resolved, getLabel, clearLabel, error, hint, isDisabled } = props;
  const [picked, setPicked] = useState<{ id: string; label: string } | null>(null);
  const known = picked?.id === value ? picked.label : undefined;
  return (
    <div className={cx('flex min-w-0 items-end gap-1', props.className)}>
      <AsyncPicker<T>
        className="min-w-0 flex-1"
        label={props.label}
        aria-label={props.label ? undefined : props['aria-label']}
        hint={hint}
        error={error}
        isDisabled={isDisabled}
        placeholder={props.placeholder}
        value={value}
        selectedLabel={value ? (known ?? resolved ?? value) : undefined}
        onChange={(next, item) => {
          if (item) setPicked({ id: item.id, label: getLabel(item) });
          onChange(next, item);
        }}
        search={props.search}
        queryKey={props.queryKey}
        getId={(i) => i.id}
        getLabel={getLabel}
        getDescription={props.getDescription}
      />
      {value && !isDisabled && (
        <ButtonUtility
          className={cx('mb-1.5', (hint || error) && 'mb-8')}
          color="tertiary"
          size="xs"
          icon={XClose}
          tooltip={clearLabel}
          aria-label={clearLabel}
          onPress={() => {
            setPicked(null);
            onChange('');
          }}
        />
      )}
    </div>
  );
}

/** Customer or supplier search-as-you-type picker. */
export function PartyPicker({
  party: role,
  onChange,
  ...props
}: Base & { party: PartyRole; onChange: (id: string, party?: Party) => void }) {
  const { t } = useTranslation();
  const resolved = useQuery({
    queryKey: financeKeys.detail(role, props.value),
    queryFn: ({ signal }) => getParty(role, props.value, signal),
    enabled: Boolean(props.value),
    retry: false,
    staleTime: 5 * 60_000,
  });
  return (
    <ClearablePicker<Party>
      {...props}
      onChange={onChange}
      resolved={resolved.data?.name}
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
export function UserLinkPicker({ onChange, ...props }: Base & { onChange: (id: string) => void }) {
  const { t } = useTranslation();
  const linked = useQuery({
    queryKey: [...memberKeys.lists(), 'directory', 'ids', props.value],
    queryFn: ({ signal }) => listDirectory({ ids: [props.value] }, signal),
    enabled: Boolean(props.value),
    staleTime: 5 * 60_000,
  });
  return (
    <ClearablePicker<DirectoryEntry>
      {...props}
      label={props.label ?? t('finance.parties.userLink')}
      hint={props.hint ?? t('finance.parties.userLinkHint')}
      onChange={(id) => onChange(id)}
      resolved={linked.data?.items[0]?.display_name}
      search={async (q, signal) => (await listDirectory({ q, limit: 10 }, signal)).items}
      queryKey={[...memberKeys.lists(), 'directory', 'finance-picker']}
      getLabel={(m) => m.display_name}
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
}: Base & {
  site?: string;
  /** Line number, for the accessible name. */
  line: number;
  onChange: (id: string, name?: string, unit?: string) => void;
}) {
  const { t } = useTranslation();
  const linked = useQuery({
    queryKey: ['inventory', 'detail', props.value],
    queryFn: ({ signal }) => getItem(props.value, signal),
    enabled: Boolean(props.value),
    retry: false,
    staleTime: 5 * 60_000,
  });
  return (
    <ClearablePicker<Item>
      {...props}
      aria-label={t('finance.purchases.itemSearch', { n: line })}
      onChange={(id, item) => onChange(id, item?.name, item?.unit)}
      resolved={linked.data?.name}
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
export function PurchasePicker({ onChange, ...props }: Base & { onChange: (id: string) => void }) {
  const { t } = useTranslation();
  const resolved = useQuery({
    queryKey: ['hovercard-free', 'purchase', props.value],
    queryFn: ({ signal }) => getPurchase(props.value, signal),
    enabled: Boolean(props.value),
    retry: false,
    staleTime: 5 * 60_000,
  });
  return (
    <ClearablePicker<Purchase>
      {...props}
      onChange={(id) => onChange(id)}
      resolved={resolved.data?.title}
      search={async (q, signal) => (await listPurchases({ q, limit: 10 }, signal)).items}
      queryKey={['finance', 'purchases', 'picker']}
      getLabel={(p) => p.title}
      getDescription={(p) => t(`finance.statuses.purchase.${p.status}`)}
      placeholder={t('finance.purchases.pickerPlaceholder')}
      clearLabel={t('finance.purchases.pickerClear')}
    />
  );
}
