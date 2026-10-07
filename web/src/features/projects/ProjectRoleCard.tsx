import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { Role, Subject } from '../../api/authzTypes';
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
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Pagination } from '../../components/Pagination';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { MemberPicker } from '../admin/MemberPicker';
import { MemberName } from './MemberName';
import { grantNames, ProjectPermissions, projectGrants } from './ProjectPermissions';
import { projectKeys } from './queries';

/** One project role: its permissions on the project and its members. */
export function ProjectRoleCard({ project, role }: { project: Project; role: Role }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [perms, setPerms] = useState(() => grantNames(role.grants));
  const refresh = () => client.invalidateQueries({ queryKey: projectKeys.roles(project.id) });
  const saveGrants = useMutation({
    mutationFn: () => replaceProjectRoleGrants(project, role.id, projectGrants(project, perms)),
    onSuccess: refresh,
  });
  const remove = useMutation({
    mutationFn: () => deleteProjectRole(project, role.id),
    onSuccess: refresh,
  });
  const dirty = perms.slice().sort().join() !== grantNames(role.grants).sort().join();
  return (
    <details className="section">
      <summary>
        <strong>{role.name}</strong>{' '}
        {role.description && <span className="muted">{role.description}</span>}
      </summary>
      <ProjectPermissions
        project={project}
        value={perms}
        onChange={setPerms}
        legend={t('projects.members.permissions')}
      />
      <div className="actions">
        <button
          type="button"
          className="button button-primary"
          disabled={!dirty || saveGrants.isPending}
          onClick={() => saveGrants.mutate()}
        >
          {t('projects.members.savePermissions')}
        </button>
        <ConfirmAction
          danger
          label={t('projects.members.deleteRole')}
          message={t('projects.removeConfirm', { name: role.name })}
          onConfirm={() => remove.mutateAsync()}
        />
      </div>
      {saveGrants.isSuccess && !dirty && <p role="status">{t('common.saved')}</p>}
      {(saveGrants.error ?? remove.error) ? (
        <ProblemAlert error={saveGrants.error ?? remove.error} />
      ) : null}
      <RoleMembers project={project} role={role} />
    </details>
  );
}

function RoleMembers({ project, role }: { project: Project; role: Role }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const pager = useCursorPagination(role.id);
  const [picked, setPicked] = useState<Member[]>([]);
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
    onSuccess: () => {
      setPicked([]);
      refresh();
    },
  });
  const unassign = useMutation({
    mutationFn: (subject: Subject) => unassignProjectRole(project, role.id, [subject]),
    onSuccess: refresh,
  });
  return (
    <div>
      <h4>{t('projects.members.roleMembers')}</h4>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('assignments.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((a) => (
                  <li key={a.id}>
                    <span>
                      {a.subject_kind === 'user' ? (
                        <MemberName id={a.subject_id} />
                      ) : (
                        <code>{a.subject_id}</code>
                      )}{' '}
                      <span className="badge">{t(`assignments.kinds.${a.subject_kind}`)}</span>
                    </span>
                    <button
                      type="button"
                      className="button button-small"
                      disabled={unassign.isPending}
                      onClick={() => unassign.mutate({ kind: a.subject_kind, id: a.subject_id })}
                    >
                      {t('common.remove')}
                    </button>
                  </li>
                ))}
              </ul>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
      {can(Permissions.membersRead) ? (
        <div className="section">
          <MemberPicker selected={picked} onChange={setPicked} />
          <button
            type="button"
            className="button button-primary"
            disabled={picked.length === 0 || assign.isPending}
            onClick={() => assign.mutate(picked.map((m) => ({ kind: 'user', id: m.id })))}
          >
            {t('assignments.assign', { count: picked.length })}
          </button>
        </div>
      ) : (
        <p className="muted hint">{t('projects.members.noDirectory')}</p>
      )}
      {(assign.error ?? unassign.error) ? (
        <ProblemAlert error={assign.error ?? unassign.error} />
      ) : null}
    </div>
  );
}
