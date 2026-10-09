import { useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteBudget, listBudgets } from '../../api/financeOps';
import type { Budget } from '../../api/financeOpsTypes';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { TextInput } from '../../components/form/fields';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { StatusBadge } from '../../components/StatusBadge';
import { Permissions } from '../../lib/permissions';
import { ProjectPicker } from '../projects/ProjectPicker';
import { capable } from './access';
import { BudgetBar } from './BudgetBar';
import { BudgetFormModal } from './BudgetFormModal';
import { NEW } from './overlays';
import { currentYear, financeKeys } from './queries';
import { SiteField, useSiteName } from './ui';
import { useActionDialog } from './useActionDialog';
import { usePagedList } from './usePagedList';

/** Site and project budgets of a fiscal year with their consumption. */
export function BudgetsPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const siteName = useSiteName();
  const dialog = useActionDialog();
  const modal = useRouteOverlay('budget');
  const [site, setSite] = useState('');
  const [project, setProject] = useState('');
  const [year, setYear] = useState(String(currentYear()));
  const manage = can(Permissions.budgetManage);
  const filters = {
    site: site || undefined,
    project: project || undefined,
    year: /^\d{4}$/.test(year) ? Number(year) : undefined,
  };
  const { query, pagination } = usePagedList(financeKeys.list('budgets'), filters, listBudgets);
  const editing =
    modal.id && modal.id !== NEW ? query.data?.items.find((b) => b.id === modal.id) : undefined;

  const columns: Column<Budget>[] = [
    {
      id: 'name',
      header: t('finance.budgets.name'),
      isRowHeader: true,
      cell: (b) => (
        <span className="flex min-w-0 flex-col">
          <span className="block max-w-48 truncate">{b.name}</span>
          <span className="text-tertiary text-xs">
            {siteName(b.site_id)} · {b.fiscal_year}
          </span>
        </span>
      ),
    },
    {
      id: 'scope',
      header: t('finance.budgets.scope'),
      hideBelow: 'md',
      cell: (b) => (
        <StatusBadge dot={false} tone={b.project_id ? 'blue' : 'gray'}>
          {t(b.project_id ? 'finance.budgets.projectBudget' : 'finance.budgets.siteBudget')}
        </StatusBadge>
      ),
    },
    {
      id: 'consumption',
      header: t('finance.budgets.consumptionHeader'),
      className: 'min-w-56 whitespace-normal',
      cell: (b) => <BudgetBar budget={b} />,
    },
  ];
  const actions = (b: Budget): RowAction[] => [
    ...(capable(b, 'edit', manage)
      ? [{ id: 'edit', label: t('common.edit'), onAction: () => modal.open({ id: b.id }) }]
      : []),
    ...(capable(b, 'delete', manage)
      ? [
          {
            id: 'delete',
            label: t('common.delete'),
            destructive: true,
            onAction: () =>
              dialog.ask({
                title: t('finance.budgets.deleteConfirm', { name: b.name }),
                confirmLabel: t('common.delete'),
                destructive: true,
                sensitive: true,
                success: t('finance.deleted'),
                run: async () => {
                  await deleteBudget(b.id);
                  await client.invalidateQueries({ queryKey: financeKeys.list('budgets') });
                },
              }),
          },
        ]
      : []),
  ];

  return (
    <section aria-labelledby="budgets-title" data-ui>
      <PageHeader
        titleId="budgets-title"
        title={t('finance.sections.budgets')}
        actions={
          manage && (
            <Button iconLeading={Plus} size="md" onPress={() => modal.open({ id: NEW })}>
              {t('finance.budgets.new')}
            </Button>
          )
        }
      />
      <FilterBar>
        <SiteField value={site} onChange={setSite} withAll />
        <ProjectPicker label={t('finance.fields.project')} value={project} onChange={setProject} />
        <TextInput
          label={t('finance.fields.year')}
          inputMode="numeric"
          maxLength={4}
          value={year}
          onChange={setYear}
        />
      </FilterBar>
      <DataTable
        label={t('finance.sections.budgets')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(b) => b.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('finance.budgets.empty')} />}
        rowActions={actions}
        pagination={pagination}
      />
      {dialog.element}
      {manage && modal.isOpen && modal.id === NEW && <BudgetFormModal onClose={modal.close} />}
      {modal.isOpen && editing && (
        <BudgetFormModal key={editing.id} budget={editing} onClose={modal.close} />
      )}
    </section>
  );
}
