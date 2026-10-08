import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { ChevronDown } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { Role, Subject } from '../../api/authzTypes';
import { listMembers } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import {
  assignProjectRole,
  deleteProjectRole,
  listProjectRoleAssignments,
  replaceProjectRoleGrants,
  unassignProjectRole,
} from '../../api/projectAccess';
import type { Project } from '../../api/projectTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { AsyncPicker } from '../../components/form/AsyncPicker';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { memberKeys } from '../members/queries';
import { MemberName } from './MemberName';
import { grantNames, ProjectPermissions, projectGrants } from './ProjectPermissions';
import { projectKeys } from './queries';

/** One project role: its permissions on the project and its members (collapsible card). */
export function ProjectRoleCard({ project, role }: { project: Project; role: Role }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const [perms, setPerms] = useState(() => grantNames(role.grants));
  const refresh = () => client.invalidateQueries({ queryKey: projectKeys.roles(project.id) });
  const saveGrants = useMutation({
    mutationFn: () => replaceProjectRoleGrants(project, role.id, projectGrants(project, perms)),
    onSuccess: () => {
      toast.success(t('common.saved'));
      void refresh();
    },
  });
  const remove = useMutation({
    mutationFn: () => deleteProjectRole(project, role.id),
    onSuccess: refresh,
  });
  const dirty = perms.slice().sort().join() !== grantNames(role.grants).sort().join();

  async function removeRole() {
    const ok = await confirm({
      title: t('projects.removeConfirm', { name: role.name }),
      confirmLabel: t('projects.members.deleteRole'),
      destructive: true,
    });
    if (ok) remove.mutate();
  }

  return (
    <details className="group rounded-xl bg-primary shadow-xs ring-1 ring-secondary" data-ui>
      <summary className="flex cursor-pointer list-none items-center gap-3 rounded-xl px-4 py-3 outline-focus-ring hover:bg-primary_hover focus-visible:outline-2 [&::-webkit-details-marker]:hidden">
        <span className="min-w-0 flex-1">
          <span className="block truncate font-semibold text-primary text-sm">{role.name}</span>
          {role.description && (
            <span className="block truncate text-sm text-tertiary">{role.description}</span>
          )}
        </span>
        <ChevronDown
          className="size-5 shrink-0 text-fg-quaternary transition-transform group-open:rotate-180"
          aria-hidden="true"
        />
      </summary>
      <div className="flex flex-col gap-4 border-secondary border-t px-4 py-4">
        <ProjectPermissions
          project={project}
          value={perms}
          onChange={setPerms}
          legend={t('projects.members.permissions')}
        />
        <div className="flex flex-wrap gap-3">
          <Button
            size="sm"
            isDisabled={!dirty}
            isLoading={saveGrants.isPending}
            onPress={() => saveGrants.mutate()}
          >
            {t('projects.members.savePermissions')}
          </Button>
          <Button color="secondary-destructive" size="sm" onPress={removeRole}>
            {t('projects.members.deleteRole')}
          </Button>
        </div>
        {(saveGrants.error ?? remove.error) ? (
          <ProblemAlert error={saveGrants.error ?? remove.error} />
        ) : null}
        <RoleMembers project={project} role={role} />
      </div>
    </details>
  );
}

function RoleMembers({ project, role }: { project: Project; role: Role }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const pager = useCursorPagination(role.id);
  const key = [...projectKeys.roles(project.id), role.id, 'assignments'];
  const query = useQuery({
    queryKey: [...key, pager.cursor],
    queryFn: ({ signal }) =>
      listProjectRoleAssignments(project, role.id, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const refresh = () => {
    void client.invalidateQueries({ queryKey: key });
    void client.invalidateQueries({ queryKey: projectKeys.detail(project.id) });
  };
  const assign = useMutation({
    mutationFn: (subjects: Subject[]) => assignProjectRole(project, role.id, subjects),
    onSuccess: refresh,
  });
  const unassign = useMutation({
    mutationFn: (subject: Subject) => unassignProjectRole(project, role.id, [subject]),
    onSuccess: refresh,
  });

  return (
    <div className="flex flex-col gap-3">
      <h4 className="font-semibold text-primary text-sm">{t('projects.members.roleMembers')}</h4>
      {can(Permissions.membersRead) ? (
        <AsyncPicker<Member>
          // Remounted after each assignment so the search field empties.
          key={assign.submittedAt}
          label={t('assignments.searchMembers')}
          placeholder={t('members.searchPlaceholder')}
          value=""
          isDisabled={assign.isPending}
          onChange={(id) => assign.mutate([{ kind: 'user', id }])}
          search={async (q, signal) => (await listMembers({ q, limit: 10 }, signal)).items}
          queryKey={[...memberKeys.lists(), 'picker']}
          getId={(m) => m.id}
          getLabel={(m) => m.display_name}
          getDescription={(m) => m.workspace_email}
        />
      ) : (
        <p className="text-sm text-tertiary">{t('projects.members.noDirectory')}</p>
      )}
      <DataTable
        label={t('projects.members.roleMembers')}
        columns={[
          {
            id: 'subject',
            header: t('projects.fields.members'),
            isRowHeader: true,
            cell: (a) =>
              a.subject_kind === 'user' ? (
                <MemberName id={a.subject_id} />
              ) : (
                <code>{a.subject_id}</code>
              ),
          },
          {
            id: 'kind',
            header: t('projects.members.subjectKind'),
            hideBelow: 'sm',
            cell: (a) => (
              <StatusBadge dot={false}>{t(`assignments.kinds.${a.subject_kind}`)}</StatusBadge>
            ),
          },
        ]}
        rows={query.data?.items}
        getRowId={(a) => a.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('assignments.empty')} />}
        rowActions={(a) => [
          {
            id: 'unassign',
            label: t('common.remove'),
            destructive: true,
            onAction: () => unassign.mutate({ kind: a.subject_kind, id: a.subject_id }),
          },
        ]}
        pagination={pager.props(query.data?.next_cursor)}
      />
      {(assign.error ?? unassign.error) ? (
        <ProblemAlert error={assign.error ?? unassign.error} />
      ) : null}
    </div>
  );
}
