import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listExpenses } from '../../api/financeOps';
import { EXPENSE_STATUSES, type ExpenseStatus } from '../../api/financeOpsTypes';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { SelectField } from '../../components/form/fields';
import { PageHeader } from '../../components/PageHeader';
import { Permissions } from '../../lib/permissions';
import { expenseColumns } from './columns';
import { ExpenseFormModal } from './ExpenseFormModal';
import { ExpensePanel } from './ExpensePanel';
import { NEW, useEditorModal, useFinancePanel } from './overlays';
import { financeKeys } from './queries';
import { Segmented } from './Segmented';
import { ALL, SiteField } from './ui';
import { usePagedList } from './usePagedList';

type Scope = 'mine' | 'queue' | 'all';

/** Expense claims: mine, approval queue and every claim the caller may approve. */
export function ExpensesPage() {
  const { t, i18n } = useTranslation();
  const { me, can } = useSession();
  const panel = useFinancePanel('expense');
  const editor = useEditorModal('expense-edit');
  const approver = can(Permissions.expenseApprove);
  const scopes: Scope[] = approver ? ['mine', 'queue', 'all'] : ['mine'];
  const [scope, setScope] = useState<Scope>('mine');
  const [status, setStatus] = useState<ExpenseStatus | ''>('');
  const [site, setSite] = useState('');
  const filters = {
    mine: scope === 'mine' || undefined,
    status: scope === 'queue' ? 'submitted' : status || undefined,
    site: site || undefined,
  };
  const { query, pagination } = usePagedList(financeKeys.list('expenses'), filters, listExpenses);
  return (
    <section aria-labelledby="expenses-title" data-ui>
      <PageHeader
        titleId="expenses-title"
        title={t('finance.sections.expenses')}
        actions={
          <>
            {scopes.length > 1 && (
              <Segmented
                legend={t('finance.purchases.scope')}
                options={scopes.map((s) => ({ key: s, label: t(`finance.expenses.scopes.${s}`) }))}
                value={scope}
                onChange={setScope}
              />
            )}
            {can(Permissions.expenseSubmit) && (
              <Button iconLeading={Plus} size="md" onPress={() => editor.open({ doc: NEW })}>
                {t('finance.expenses.new')}
              </Button>
            )}
          </>
        }
      />
      <FilterBar
        onReset={
          status || site
            ? () => {
                setStatus('');
                setSite('');
              }
            : undefined
        }
      >
        {scope !== 'queue' && (
          <SelectField
            label={t('finance.fields.status')}
            value={status || ALL}
            onChange={(s) => setStatus(s === ALL ? '' : (s as ExpenseStatus))}
            options={[
              { id: ALL, label: t('finance.all') },
              ...EXPENSE_STATUSES.map((s) => ({
                id: s,
                label: t(`finance.statuses.expense.${s}`),
              })),
            ]}
          />
        )}
        <SiteField value={site} onChange={setSite} withAll />
      </FilterBar>
      <DataTable
        label={t('finance.sections.expenses')}
        columns={expenseColumns(t, i18n.language, me.id)}
        rows={query.data?.items}
        getRowId={(e) => e.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('finance.expenses.empty')} />}
        onRowAction={(e) => panel.open({ id: e.id })}
        pagination={pagination}
      />
      <ExpensePanel />
      {editor.isOpen && editor.id && (
        <ExpenseFormModal
          key={editor.id}
          id={editor.id === NEW ? undefined : editor.id}
          onClose={editor.close}
          onCreated={(e) =>
            panel.open({ id: e.id, modal: undefined, doc: undefined }, { replace: true })
          }
        />
      )}
    </section>
  );
}
