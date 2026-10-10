import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Trash01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { deleteRole, getRole } from '../../api/authz';
import type { Role } from '../../api/authzTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { DetailList } from '../../components/DetailList';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { authzKeys } from '../authz/queries';
import { ROLE_TABS, type RoleTab, useItemModal, useRolePanel } from './overlays';
import { RoleAssignments } from './RoleAssignments';
import { RoleGrants } from './RoleGrants';

/** Role slide-out (`?panel=role&id=…&tab=…`): details, grants editor and holders. */
export function RolePanel() {
  const { t } = useTranslation();
  const panel = useRolePanel();
  const id = panel.id ?? '';
  const query = useQuery({
    queryKey: authzKeys.role(id),
    queryFn: ({ signal }) => getRole(id, signal),
    enabled: panel.isOpen && id !== '',
  });
  const role = query.data;
  return (
    <AppSlideout
      isOpen={panel.isOpen && id !== ''}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={role?.name ?? t('roles.detailTitle')}
      description={role?.system && <StatusBadge tone="gray">{t('roles.system')}</StatusBadge>}
    >
      <QueryState query={query} lines={8}>
        {(r) => (
          <RoleTabs
            role={r}
            tab={panel.get('tab')}
            onTab={(tab) => panel.open({ id: r.id, tab }, { replace: true })}
            onDeleted={panel.close}
          />
        )}
      </QueryState>
    </AppSlideout>
  );
}

interface RoleTabsProps {
  role: Role;
  tab?: string;
  onTab: (tab: RoleTab) => void;
  onDeleted: () => void;
}

function RoleTabs({ role, tab, onTab, onDeleted }: RoleTabsProps) {
  const { t } = useTranslation();
  const active = ROLE_TABS.find((k) => k === tab) ?? 'overview';
  const prefix = `role-${role.id}`;
  return (
    <>
      <Tabs
        label={t('roles.tabs.label')}
        idPrefix={prefix}
        tabs={ROLE_TABS.map((key) => ({ key, label: t(`roles.tabs.${key}`) }))}
        value={active}
        onChange={onTab}
      />
      <div {...tabPanelProps(prefix, active)} className="outline-hidden">
        {active === 'overview' && <RoleOverview role={role} onDeleted={onDeleted} />}
        {/* Keyed by version: a saved role resets the local edits. */}
        {active === 'grants' && <RoleGrants key={role.version ?? role.updated_at} role={role} />}
        {active === 'assignments' && <RoleAssignments roleId={role.id} />}
      </div>
    </>
  );
}

function RoleOverview({ role, onDeleted }: { role: Role; onDeleted: () => void }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const confirm = useConfirm();
  const edit = useItemModal('role-edit');
  const remove = useMutation({
    mutationFn: () => deleteRole(role.id),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: authzKeys.roles });
      toast.success(t('roles.deleted'));
      onDeleted();
    },
  });

  async function onDelete() {
    const ok = await confirm({
      title: t('roles.delete'),
      description: t('roles.deleteConfirm', { name: role.name }),
      confirmLabel: t('roles.delete'),
      destructive: true,
      typeToConfirm: role.name,
    });
    if (ok) remove.mutate();
  }

  return (
    <div className="flex flex-col gap-6">
      <DetailList
        items={[
          { label: t('roles.name'), value: role.name },
          { label: t('roles.grantsCount'), value: String((role.grants ?? []).length) },
          { label: t('roles.description'), value: role.description, wide: true },
          {
            label: t('roles.keycloakRole'),
            value: role.keycloak_role && <code>{role.keycloak_role}</code>,
            wide: true,
          },
        ]}
      />
      <p className="text-sm text-tertiary">{t('roles.keycloakHint')}</p>
      <div className="flex flex-wrap gap-3">
        {can(Permissions.rolesUpdate) && (
          <Button
            color="secondary"
            size="sm"
            iconLeading={Edit01}
            onPress={() => edit.open({ item: role.id })}
          >
            {t('common.edit')}
          </Button>
        )}
        {!role.system && can(Permissions.rolesDelete) && (
          <Button
            color="secondary-destructive"
            size="sm"
            iconLeading={Trash01}
            onPress={onDelete}
            isLoading={remove.isPending}
          >
            {t('roles.delete')}
          </Button>
        )}
      </div>
      {remove.isError && <ProblemAlert error={remove.error} />}
    </div>
  );
}
