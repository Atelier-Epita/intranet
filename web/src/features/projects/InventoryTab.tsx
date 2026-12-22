import { Link } from '@tanstack/react-router';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listItems } from '../../api/inventory';
import type { Project } from '../../api/projectTypes';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { SectionHeader } from '../../components/SectionHeader';
import { StatusBadge } from '../../components/StatusBadge';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';

/** Inventory items owned by a project (`project_id`). */
export function InventoryTab({ project }: { project: Project }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const allowed = can(Permissions.inventoryRead);
  const list = usePagedList(['inventory', 'list', 'project'], { project: project.id }, listItems, {
    enabled: allowed,
  });
  if (!allowed) return <p className="text-sm text-tertiary">{t('problem.forbidden')}</p>;
  return (
    <section aria-labelledby="project-items-title">
      <SectionHeader title={t('projects.tabs.inventory')} titleId="project-items-title">
        {can(Permissions.inventoryCreate) && (
          <Link
            to="/app/inventory/new"
            className="touch-target relative inline-flex min-h-9 items-center gap-1.5 rounded-lg bg-primary px-3 py-2 font-semibold text-secondary text-sm shadow-xs outline-focus-ring ring-1 ring-primary ring-inset hover:bg-primary_hover focus-visible:outline-2 focus-visible:outline-offset-2"
          >
            <Plus className="size-4" aria-hidden="true" />
            {t('projects.inventory.add')}
          </Link>
        )}
      </SectionHeader>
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
        {...list}
        getRowId={(item) => item.id}
        empty={<EmptyState compact title={t('projects.inventory.empty')} />}
      />
    </section>
  );
}
