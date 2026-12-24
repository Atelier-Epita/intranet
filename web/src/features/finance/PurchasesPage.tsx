import { useTranslation } from 'react-i18next';
import { listPurchases } from '../../api/financeOps';
import { PURCHASE_STATUSES } from '../../api/financeOpsTypes';
import { useSession } from '../../app/SessionContext';
import { FilterBar } from '../../components/FilterBar';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlChoice, useUrlFilter, useUrlSearch, useUrlSort } from '../../lib/useUrlFilters';
import { SiteField } from '../common/SiteField';
import { purchaseColumns } from './columns';
import { StatusFilter } from './DocFilters';
import { DocumentListPage } from './DocumentListPage';
import { PurchaseFormModal } from './PurchaseFormModal';
import { PurchasePanel } from './PurchasePanel';
import { financeKeys } from './queries';
import { type Scope, ScopeSwitch } from './ScopeSwitch';

/** Purchases: my requests, approval queue (approvers) and every visible purchase. */
export function PurchasesPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const approver = can(Permissions.purchaseApprove);
  const scopes: Scope[] = [
    'mine',
    ...(approver ? (['queue'] as const) : []),
    ...(can(Permissions.purchaseRead) || approver ? (['all'] as const) : []),
  ];
  const [scope, setScope] = useUrlChoice('scope', scopes, approver ? 'queue' : 'mine');
  const [status, setStatus] = useUrlFilter('status');
  const [site, setSite] = useUrlFilter('site');
  const sort = useUrlSort('-date');
  const search = useUrlSearch();
  const list = usePagedList(
    financeKeys.list('purchases'),
    {
      mine: scope === 'mine',
      status: scope === 'queue' ? 'requested' : status,
      site,
      q: search.q,
      sort: sort.order,
    },
    listPurchases,
  );
  const reset = () => {
    setStatus('');
    setSite('');
    search.setText('');
  };
  return (
    <DocumentListPage
      kind="purchase"
      canCreate={can(Permissions.purchaseRequest)}
      scopes={<ScopeSwitch kind="purchase" scopes={scopes} value={scope} onChange={setScope} />}
      filters={
        <FilterBar
          search={{
            value: search.text,
            onChange: search.setText,
            label: t('finance.search'),
            placeholder: t('finance.searchPurchases'),
            count: list.query.data?.items.length,
          }}
          onReset={status || site || search.text ? reset : undefined}
        >
          {scope !== 'queue' && (
            <StatusFilter
              kind="purchase"
              statuses={PURCHASE_STATUSES}
              value={status}
              onChange={setStatus}
            />
          )}
          <SiteField value={site} onChange={setSite} allowAll={t('ui.filters.allSites')} />
        </FilterBar>
      }
      columns={purchaseColumns(t, i18n.language)}
      list={{ ...list, ...sort.table }}
      panel={<PurchasePanel />}
      editor={(props) => <PurchaseFormModal {...props} />}
    />
  );
}
