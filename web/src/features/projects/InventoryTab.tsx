import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listItems } from '../../api/inventory';
import type { Project } from '../../api/projectTypes';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { StatusBadge } from '../../components/StatusBadge';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';

/** Inventory items owned by a project (`project_id`). */
export function InventoryTab({ project }: { project: Project }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const pager = useCursorPagination(project.id);
  const allowed = can(Permissions.inventoryRead);
  const query = useQuery({
    queryKey: ['inventory', 'list', 'project', project.id, pager.cursor],
    queryFn: ({ signal }) =>
      listItems({ project: project.id, cursor: pager.cursor, limit: 25 }, signal),
    placeholderData: keepPreviousData,
    enabled: allowed,
  });
  if (!allowed) return <p className="text-sm text-tertiary">{t('problem.forbidden')}</p>;
  return (
    <section aria-labelledby="project-items-title">
      <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
        <h3 id="project-items-title" className="font-semibold text-md text-primary">
          {t('projects.tabs.inventory')}
        </h3>
        {can(Permissions.inventoryCreate) && (
          <Link
            to="/app/inventory/new"
            className="inline-flex min-h-9 items-center gap-1.5 rounded-lg bg-primary px-3 py-2 font-semibold text-secondary text-sm shadow-xs outline-focus-ring ring-1 ring-primary ring-inset hover:bg-primary_hover focus-visible:outline-2 focus-visible:outline-offset-2"
          >
            <Plus className="size-4" aria-hidden="true" />
            {t('projects.inventory.add')}
          </Link>
        )}
      </div>
      <DataTable
        label={t('projects.tabs.inventory')}
        columns={[
          {
            id: 'name',
            header: t('inventory.fields.name'),
            isRowHeader: true,
            cell: (item) => (
              <Link
                to="/app/inventory/$itemId"
                params={{ itemId: item.id }}
                className="font-medium text-brand-secondary underline-offset-4 hover:underline"
              >
                {item.name}
                {item.short_code && (
                  <code className="ml-1 font-normal text-tertiary text-xs">{item.short_code}</code>
                )}
              </Link>
            ),
          },
          {
            id: 'status',
            header: t('projects.fields.status'),
            cell: (item) => (
              <StatusBadge tone="gray">{t(`inventory.statuses.${item.status}`)}</StatusBadge>
            ),
          },
        ]}
        rows={query.data?.items}
        getRowId={(item) => item.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('projects.inventory.empty')} />}
        pagination={pager.props(query.data?.next_cursor)}
      />
    </section>
  );
}
