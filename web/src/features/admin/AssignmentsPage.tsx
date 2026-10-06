import { useQuery } from '@tanstack/react-query';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listRoles } from '../../api/authz';
import { QueryState } from '../../app/QueryState';
import { authzKeys } from '../authz/queries';
import { RoleAssignments } from './RoleAssignments';

/** Pick a role, then assign or unassign users in bulk. */
export function AssignmentsPage() {
  const { t } = useTranslation();
  const id = useId();
  const [roleId, setRoleId] = useState('');
  const roles = useQuery({
    queryKey: [...authzKeys.roles, 'all'],
    queryFn: ({ signal }) => listRoles({ limit: 200 }, signal),
  });
  return (
    <section aria-labelledby="assignments-title">
      <h2 id="assignments-title">{t('admin.sections.assignments')}</h2>
      <QueryState query={roles}>
        {(page) => (
          <div className="field">
            <label htmlFor={`${id}-role`}>{t('assignments.role')}</label>
            <select
              id={`${id}-role`}
              className="input"
              value={roleId}
              onChange={(e) => setRoleId(e.target.value)}
            >
              <option value="">{t('members.bulk.choose')}</option>
              {page.items.map((r) => (
                <option key={r.id} value={r.id}>
                  {r.name}
                </option>
              ))}
            </select>
          </div>
        )}
      </QueryState>
      {roleId && <RoleAssignments roleId={roleId} />}
    </section>
  );
}
