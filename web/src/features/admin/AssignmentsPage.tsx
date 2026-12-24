import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { listRoles } from '../../api/authz';
import { QueryState } from '../../app/QueryState';
import { Card } from '../../components/Card';
import { EmptyState } from '../../components/EmptyState';
import { SelectField } from '../../components/form/fields';
import { useUrlFilter } from '../../lib/useUrlFilters';
import { authzKeys } from '../authz/queries';
import { AdminHeader } from './AdminLayout';
import { RoleAssignments } from './RoleAssignments';

/** Pick a role, then assign or unassign members in bulk. */
export function AssignmentsPage() {
  const { t } = useTranslation();
  const [roleId, setRoleId] = useUrlFilter('role');
  const roles = useQuery({
    queryKey: [...authzKeys.roles, 'all'],
    queryFn: ({ signal }) => listRoles({ limit: 200 }, signal),
  });
  return (
    <section aria-labelledby="admin-assignments-title" data-ui>
      <AdminHeader section="assignments" />
      <QueryState query={roles}>
        {(page) => (
          <SelectField
            className="mb-6 w-full sm:w-80"
            label={t('assignments.role')}
            value={roleId}
            onChange={setRoleId}
            options={page.items.map((r) => ({ id: r.id, label: r.name }))}
          />
        )}
      </QueryState>
      {roleId ? (
        <RoleAssignments key={roleId} roleId={roleId} />
      ) : (
        <Card>
          <EmptyState compact title={t('assignments.pickRole')} />
        </Card>
      )}
    </section>
  );
}
