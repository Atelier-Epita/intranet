import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createRole, listRoles } from '../../api/authz';
import type { RoleInput } from '../../api/authzTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Pagination } from '../../components/Pagination';
import { serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { authzKeys } from '../authz/queries';
import { RoleFields, validateRole } from './RoleFields';

/** Global roles with creation. */
export function RolesPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const pager = useCursorPagination();
  const [creating, setCreating] = useState(false);
  const query = useQuery({
    queryKey: [...authzKeys.roles, pager.cursor],
    queryFn: ({ signal }) => listRoles({ cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  return (
    <section aria-labelledby="roles-title">
      <div className="page-header">
        <h2 id="roles-title">{t('admin.sections.roles')}</h2>
        {can(Permissions.rolesCreate) && !creating && (
          <button type="button" className="button" onClick={() => setCreating(true)}>
            {t('roles.create')}
          </button>
        )}
      </div>
      {creating && <CreateRole onCancel={() => setCreating(false)} />}
      <QueryState query={query} lines={6}>
        {(page) => (
          <>
            <div className="table-wrap">
              <table className="table">
                <thead>
                  <tr>
                    <th scope="col">{t('roles.name')}</th>
                    <th scope="col">{t('roles.description')}</th>
                    <th scope="col">{t('roles.keycloakRole')}</th>
                    <th scope="col">{t('roles.grantsCount')}</th>
                  </tr>
                </thead>
                <tbody>
                  {page.items.map((r) => (
                    <tr key={r.id}>
                      <td>
                        <Link to="/app/administration/roles/$roleId" params={{ roleId: r.id }}>
                          {r.name}
                        </Link>{' '}
                        {r.system && <span className="badge">{t('roles.system')}</span>}
                      </td>
                      <td>{r.description || '—'}</td>
                      <td>{r.keycloak_role ? <code>{r.keycloak_role}</code> : '—'}</td>
                      <td>{(r.grants ?? []).length}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )}
      </QueryState>
    </section>
  );
}

function CreateRole({ onCancel }: { onCancel: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [values, setValues] = useState<RoleInput>({ name: '', description: '', keycloak_role: '' });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: createRole,
    onSuccess: async (role) => {
      await client.invalidateQueries({ queryKey: authzKeys.roles });
      await navigate({ to: '/app/administration/roles/$roleId', params: { roleId: role.id } });
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found = validateRole(values);
    setErrors(found);
    if (Object.keys(found).length === 0) {
      mutation.mutate({
        name: values.name.trim(),
        description: values.description?.trim() || undefined,
        keycloak_role: values.keycloak_role?.trim() || undefined,
      });
    }
  }

  return (
    <form className="section" noValidate onSubmit={onSubmit}>
      <h3>{t('roles.create')}</h3>
      <RoleFields values={values} onChange={setValues} errors={errors} />
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      <div className="actions">
        <button type="submit" className="button button-primary" disabled={mutation.isPending}>
          {t('roles.createSubmit')}
        </button>
        <button type="button" className="button" onClick={onCancel}>
          {t('confirm.cancel')}
        </button>
      </div>
    </form>
  );
}
