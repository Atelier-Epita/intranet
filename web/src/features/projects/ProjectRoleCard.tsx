import { useMutation, useQueryClient } from '@tanstack/react-query';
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
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { memberKeys } from '../members/queries';
import { MemberName } from './MemberName';
import { grantNames, ProjectPermissions, projectGrants } from './ProjectPermissions';
import { projectKeys } from './queries';

/** One project role: its permissions on the project and its members (collapsible card). */
export function ProjectRoleCard({ project, role }: { project: Project; role: Role }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirmDelete = useConfirmDelete();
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
  const error = saveGrants.error ?? remove.error;
  const dirty = perms.slice().sort().join() !== grantNames(role.grants).sort().join();

  async function removeRole() {
    const ok = await confirmDelete(
      t('projects.removeConfirm', { name: role.name }),
      undefined,
      t('projects.members.deleteRole'),
    );
    if (ok) remove.mutate();
  }

  return (
    <details className="group bg-primary ring-secondary rounded-xl shadow-xs ring-1" data-ui>
      <summary className="outline-focus-ring hover:bg-primary_hover flex cursor-pointer list-none items-center gap-3 rounded-xl px-4 py-3 focus-visible:outline-2 [&::-webkit-details-marker]:hidden">
        <span className="min-w-0 flex-1">
          <span className="text-primary block truncate text-sm font-semibold">{role.name}</span>
          {role.description && (
            <span className="text-tertiary block truncate text-sm">{role.description}</span>
          )}
        </span>
        <ChevronDown
          className="text-fg-quaternary size-5 shrink-0 transition-transform group-open:rotate-180"
          aria-hidden="true"
        />
      </summary>
      <div className="border-secondary flex flex-col gap-4 border-t px-4 py-4">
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
        {error ? <ProblemAlert error={error} /> : null}
        <RoleMembers project={project} role={role} />
      </div>
    </details>
  );
}

function RoleMembers({ project, role }: { project: Project; role: Role }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const key = [...projectKeys.roles(project.id), role.id, 'assignments'];
  const list = usePagedList(
    key,
    {},
    (page, signal) => listProjectRoleAssignments(project, role.id, page, signal),
    { limit: null },
  );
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

  const error = assign.error ?? unassign.error;

  return (
    <div className="flex flex-col gap-3">
      <h4 className="text-primary text-sm font-semibold">{t('projects.members.roleMembers')}</h4>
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
        <p className="text-tertiary text-sm">{t('projects.members.noDirectory')}</p>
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
        {...list}
        getRowId={(a) => a.id}
        empty={<EmptyState compact title={t('assignments.empty')} />}
        rowActions={(a) => [
          {
            id: 'unassign',
            label: t('common.remove'),
            destructive: true,
            onAction: () => unassign.mutate({ kind: a.subject_kind, id: a.subject_id }),
          },
        ]}
      />
      {error ? <ProblemAlert error={error} /> : null}
    </div>
  );
}
