import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { assignRole, listRoleAssignments, unassignRole } from '../../api/authz';
import type { Assignment, Subject } from '../../api/authzTypes';
import { getMember } from '../../api/members';
import type { Member } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { authzKeys } from '../authz/queries';
import { memberKeys } from '../members/queries';
import { MemberPicker } from './MemberPicker';

/** Name of a user subject when members are readable, its ID otherwise. */
function SubjectName({ a }: { a: Assignment }) {
  const { can } = useSession();
  const enabled = a.subject_kind === 'user' && can(Permissions.membersRead);
  const query = useQuery({
    queryKey: memberKeys.detail(a.subject_id),
    queryFn: ({ signal }) => getMember(a.subject_id, false, signal),
    enabled,
    retry: false,
    staleTime: 5 * 60_000,
  });
  return query.data ? query.data.display_name : <code>{a.subject_id}</code>;
}

function AssignmentLabel({ a }: { a: Assignment }) {
  const { t } = useTranslation();
  return (
    <>
      <SubjectName a={a} />{' '}
      <span className="badge">{t(`assignments.kinds.${a.subject_kind}`)}</span>{' '}
      {a.source === 'keycloak' && <span className="badge">{t('assignments.fromKeycloak')}</span>}
    </>
  );
}

/** Assignments of a role with bulk assign (member search) and bulk unassign. */
export function RoleAssignments({ roleId }: { roleId: string }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const pager = useCursorPagination(roleId);
  const [checked, setChecked] = useState<Set<string>>(new Set());
  const [picked, setPicked] = useState<Member[]>([]);
  const key = authzKeys.roleAssignments(roleId);
  const query = useQuery({
    queryKey: [...key, pager.cursor],
    queryFn: ({ signal }) => listRoleAssignments(roleId, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const refresh = () => client.invalidateQueries({ queryKey: key });
  const assign = useMutation({
    mutationFn: (subjects: Subject[]) => assignRole(roleId, subjects),
    onSuccess: () => {
      setPicked([]);
      void refresh();
    },
  });
  const unassign = useMutation({
    mutationFn: (subjects: Subject[]) => unassignRole(roleId, subjects),
    onSuccess: () => {
      setChecked(new Set());
      void refresh();
    },
  });
  const canAssign = can(Permissions.rolesAssign);
  const toggle = (id: string) => {
    const next = new Set(checked);
    if (next.has(id)) next.delete(id);
    else next.add(id);
    setChecked(next);
  };

  return (
    <div>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('assignments.empty')}</p>
          ) : (
            <>
              <ul className="checks" aria-label={t('assignments.current')}>
                {page.items.map((a) => (
                  <li key={a.id}>
                    {canAssign && a.source === 'manual' ? (
                      <label>
                        <input
                          type="checkbox"
                          checked={checked.has(`${a.subject_kind}:${a.subject_id}`)}
                          onChange={() => toggle(`${a.subject_kind}:${a.subject_id}`)}
                        />
                        <AssignmentLabel a={a} />
                      </label>
                    ) : (
                      <AssignmentLabel a={a} />
                    )}
                  </li>
                ))}
              </ul>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
      {canAssign && checked.size > 0 && (
        <button
          type="button"
          className="button button-danger"
          disabled={unassign.isPending}
          onClick={() =>
            unassign.mutate(
              [...checked].map((s) => {
                const [kind, ...rest] = s.split(':');
                return { kind: kind as Subject['kind'], id: rest.join(':') };
              }),
            )
          }
        >
          {t('assignments.unassign', { count: checked.size })}
        </button>
      )}
      {canAssign && (
        <div className="section">
          <h4>{t('assignments.add')}</h4>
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
      )}
      {(assign.error ?? unassign.error) ? (
        <ProblemAlert error={assign.error ?? unassign.error} />
      ) : null}
    </div>
  );
}
