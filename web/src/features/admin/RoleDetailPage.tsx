import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteRole, getRole, replaceRoleGrants, updateRole } from '../../api/authz';
import type { Grant, Role } from '../../api/authzTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ConfirmAction } from '../../components/ConfirmAction';
import { serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { GrantsEditor } from '../authz/GrantsEditor';
import { authzKeys, usePermissionCatalogue } from '../authz/queries';
import { useSites } from '../members/queries';
import { RoleAssignments } from './RoleAssignments';
import { RoleFields, validateRole } from './RoleFields';

/** Role detail: properties, Keycloak mapping, grants and assignments. */
export function RoleDetailPage({ roleId }: { roleId: string }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: authzKeys.role(roleId),
    queryFn: ({ signal }) => getRole(roleId, signal),
  });
  return (
    <section aria-labelledby="role-title">
      <p>
        <Link to="/app/administration/roles">{t('roles.back')}</Link>
      </p>
      <QueryState query={query} lines={6}>
        {(role) => (
          <>
            <h2 id="role-title">
              {role.name} {role.system && <span className="badge">{t('roles.system')}</span>}
            </h2>
            <RoleInfo key={`info-${role.version ?? role.updated_at}`} role={role} />
            <RoleGrants key={`grants-${role.version ?? role.updated_at}`} role={role} />
            <section className="section" aria-labelledby="role-assignments-title">
              <h3 id="role-assignments-title">{t('admin.sections.assignments')}</h3>
              <RoleAssignments roleId={role.id} />
            </section>
            <DeleteRole role={role} />
          </>
        )}
      </QueryState>
    </section>
  );
}

function RoleInfo({ role }: { role: Role }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const editable = can(Permissions.rolesUpdate);
  const [values, setValues] = useState({
    name: role.name,
    description: role.description ?? '',
    keycloak_role: role.keycloak_role ?? '',
  });
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () =>
      updateRole(role.id, {
        name: values.name.trim(),
        description: values.description.trim(),
        keycloak_role: values.keycloak_role.trim(),
      }),
    onSuccess: (r) => {
      client.setQueryData(authzKeys.role(role.id), r);
      void client.invalidateQueries({ queryKey: authzKeys.roles, exact: false });
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    const found = validateRole(values);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <form noValidate onSubmit={onSubmit}>
      <RoleFields
        values={values}
        onChange={(v) =>
          setValues({
            name: v.name,
            description: v.description ?? '',
            keycloak_role: v.keycloak_role ?? '',
          })
        }
        errors={errors}
        disabled={!editable}
      />
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      {mutation.isSuccess && <p role="status">{t('common.saved')}</p>}
      {editable && (
        <button type="submit" className="button" disabled={mutation.isPending}>
          {t('common.save')}
        </button>
      )}
    </form>
  );
}

function RoleGrants({ role }: { role: Role }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const catalogue = usePermissionCatalogue();
  const sites = useSites();
  const editable = can(Permissions.rolesUpdate);
  const [grants, setGrants] = useState<Grant[]>(role.grants ?? []);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () => replaceRoleGrants(role.id, grants),
    onSuccess: (r) => {
      setErrors({});
      client.setQueryData(authzKeys.role(role.id), r);
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });
  const dirty = JSON.stringify(grants) !== JSON.stringify(role.grants ?? []);

  return (
    <section className="section" aria-labelledby="grants-title">
      <h3 id="grants-title">{t('roles.grants')}</h3>
      <p className="muted hint">{t('roles.grantsHint')}</p>
      <QueryState query={catalogue}>
        {(perms) => (
          <GrantsEditor
            value={grants}
            onChange={setGrants}
            permissions={perms}
            sites={sites.data ?? []}
            errors={errors}
            readOnly={!editable}
          />
        )}
      </QueryState>
      {mutation.isError && <ProblemAlert error={mutation.error} />}
      {editable && (
        <div className="actions">
          <button
            type="button"
            className="button button-primary"
            disabled={!dirty || mutation.isPending}
            onClick={() => mutation.mutate()}
          >
            {t('roles.saveGrants')}
          </button>
          {dirty && (
            <button type="button" className="button" onClick={() => setGrants(role.grants ?? [])}>
              {t('roles.resetGrants')}
            </button>
          )}
        </div>
      )}
    </section>
  );
}

function DeleteRole({ role }: { role: Role }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const client = useQueryClient();
  const navigate = useNavigate();
  const mutation = useMutation({
    mutationFn: () => deleteRole(role.id),
    onSuccess: async () => {
      await client.invalidateQueries({ queryKey: authzKeys.roles });
      await navigate({ to: '/app/administration/roles' });
    },
  });
  if (role.system || !can(Permissions.rolesDelete)) return null;
  return (
    <section className="section">
      <ConfirmAction
        danger
        label={t('roles.delete')}
        message={t('roles.deleteConfirm', { name: role.name })}
        confirmText={role.name}
        onConfirm={() => mutation.mutateAsync().catch(() => undefined)}
      />
      {mutation.isError && <ProblemAlert error={mutation.error} />}
    </section>
  );
}
