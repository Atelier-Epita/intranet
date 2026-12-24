import { useTranslation } from 'react-i18next';
import { listExpenses } from '../../api/financeOps';
import { EXPENSE_STATUSES } from '../../api/financeOpsTypes';
import { useSession } from '../../app/SessionContext';
import { FilterBar } from '../../components/FilterBar';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlChoice, useUrlFilter, useUrlSort } from '../../lib/useUrlFilters';
import { SiteField } from '../common/SiteField';
import { expenseColumns } from './columns';
import { StatusFilter } from './DocFilters';
import { DocumentListPage } from './DocumentListPage';
import { ExpenseFormModal } from './ExpenseFormModal';
import { ExpensePanel } from './ExpensePanel';
import { financeKeys } from './queries';
import { type Scope, ScopeSwitch } from './ScopeSwitch';

/** Expense claims: mine, approval queue and every claim the caller may approve. */
export function ExpensesPage() {
  const { t, i18n } = useTranslation();
  const { me, can } = useSession();
  const scopes: Scope[] = can(Permissions.expenseApprove) ? ['mine', 'queue', 'all'] : ['mine'];
  const [scope, setScope] = useUrlChoice('scope', scopes, 'mine');
  const [status, setStatus] = useUrlFilter('status');
  const [site, setSite] = useUrlFilter('site');
  const sort = useUrlSort('-date');
  const list = usePagedList(
    financeKeys.list('expenses'),
    {
      mine: scope === 'mine',
      status: scope === 'queue' ? 'submitted' : status,
      site,
      sort: sort.order,
    },
    listExpenses,
  );
  const reset = () => {
    setStatus('');
    setSite('');
  };
  return (
    <DocumentListPage
      kind="expense"
      canCreate={can(Permissions.expenseSubmit)}
      scopes={<ScopeSwitch kind="expense" scopes={scopes} value={scope} onChange={setScope} />}
      filters={
        <FilterBar onReset={status || site ? reset : undefined}>
          {scope !== 'queue' && (
            <StatusFilter
              kind="expense"
              statuses={EXPENSE_STATUSES}
              value={status}
              onChange={setStatus}
            />
          )}
          <SiteField value={site} onChange={setSite} allowAll={t('ui.filters.allSites')} />
        </FilterBar>
      }
      columns={expenseColumns(t, i18n.language, me.id)}
      list={{ ...list, ...sort.table }}
      panel={<ExpensePanel />}
      editor={(props) => <ExpenseFormModal {...props} />}
    />
  );
}
