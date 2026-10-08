import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listRoles } from '../../api/authz';
import type { Role } from '../../api/authzTypes';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { StatusBadge } from '../../components/StatusBadge';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { authzKeys } from '../authz/queries';
import { AdminHeader } from './AdminLayout';
import { useItemModal, useRolePanel } from './overlays';
import { RoleFormModal } from './RoleFormModal';
import { RolePanel } from './RolePanel';

/** Global roles: list, creation, and the role slide-out. */
export function RolesPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const panel = useRolePanel();
  const create = useRouteOverlay('role-new');
  const edit = useItemModal('role-edit');
  const pager = useCursorPagination();
  const query = useQuery({
    queryKey: [...authzKeys.roles, pager.cursor],
    queryFn: ({ signal }) => listRoles({ cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const columns: Column<Role>[] = [
    {
      id: 'name',
      header: t('roles.name'),
      isRowHeader: true,
      cell: (r) => (
        <span className="flex flex-wrap items-center gap-2">
          {r.name}
          {r.system && <StatusBadge dot={false}>{t('roles.system')}</StatusBadge>}
        </span>
      ),
    },
    {
      id: 'description',
      header: t('roles.description'),
      hideBelow: 'md',
      cell: (r) => <span className="line-clamp-2 max-w-96">{r.description || '—'}</span>,
    },
    {
      id: 'keycloak',
      header: t('roles.keycloakRole'),
      hideBelow: 'lg',
      cell: (r) => (r.keycloak_role ? <code>{r.keycloak_role}</code> : '—'),
    },
    {
      id: 'grants',
      header: t('roles.grantsCount'),
      hideBelow: 'sm',
      cell: (r) => (r.grants ?? []).length,
    },
  ];

  return (
    <section aria-labelledby="admin-roles-title" data-ui>
      <AdminHeader
        section="roles"
        actions={
          can(Permissions.rolesCreate) && (
            <Button iconLeading={Plus} onPress={() => create.open()}>
              {t('roles.create')}
            </Button>
          )
        }
      />
      <DataTable
        label={t('admin.sections.roles')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(r) => r.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        onRowAction={(r) => panel.open({ id: r.id })}
        rowActions={(r) => [
          { id: 'open', label: t('roles.open'), onAction: () => panel.open({ id: r.id }) },
          {
            id: 'grants',
            label: t('roles.grants'),
            onAction: () => panel.open({ id: r.id, tab: 'grants' }),
          },
          ...(can(Permissions.rolesUpdate)
            ? [{ id: 'edit', label: t('common.edit'), onAction: () => edit.open({ item: r.id }) }]
            : []),
        ]}
        pagination={pager.props(query.data?.next_cursor)}
      />
      <RolePanel />
      {can(Permissions.rolesCreate) && create.isOpen && (
        <RoleFormModal
          onClose={create.close}
          onSaved={(role) =>
            panel.open({ id: role.id, tab: 'grants', modal: undefined }, { replace: true })
          }
        />
      )}
      {edit.isOpen && edit.id && (
        <RoleFormModal key={edit.id} roleId={edit.id} onClose={edit.close} onSaved={edit.close} />
      )}
    </section>
  );
}
