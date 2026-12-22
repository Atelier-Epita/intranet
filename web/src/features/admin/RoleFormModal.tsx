import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createRole, getRole, updateRole } from '../../api/authz';
import type { Role, RoleInput } from '../../api/authzTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { Skeleton } from '../../components/Skeleton';
import { authzKeys } from '../authz/queries';

/** Mirrors `roles.Input` validation. */
export function validateRole(v: RoleInput): Record<string, string> {
  const errors: Record<string, string> = {};
  if (!v.name.trim()) errors.name = 'required';
  else if (v.name.trim().length > 100) errors.name = 'max';
  if ((v.description ?? '').length > 1000) errors.description = 'max';
  if ((v.keycloak_role ?? '').length > 100) errors.keycloak_role = 'max';
  return errors;
}

export interface RoleFormModalProps {
  /** Role to edit; omitted to create one. */
  roleId?: string;
  onClose: () => void;
  onSaved: (role: Role) => void;
}

/** Role creation / edition: name, description and Keycloak role mapping. */
export function RoleFormModal({ roleId, onClose, onSaved }: RoleFormModalProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const editing = roleId !== undefined;
  const query = useQuery({
    queryKey: authzKeys.role(roleId ?? ''),
    queryFn: ({ signal }) => getRole(roleId ?? '', signal),
    enabled: editing,
  });
  const [values, setValues] = useState<Required<Omit<RoleInput, 'grants'>> | null>(
    editing ? null : { name: '', description: '', keycloak_role: '' },
  );
  if (!values && query.data) {
    setValues({
      name: query.data.name,
      description: query.data.description ?? '',
      keycloak_role: query.data.keycloak_role ?? '',
    });
  }
  const { errors, modal } = useFormSave({
    validate: () => (values ? { input: values, errors: validateRole(values) } : {}),
    save: async (v) => {
      const name = v.name.trim();
      const description = v.description.trim();
      const keycloak_role = v.keycloak_role.trim();
      const role = await (roleId
        ? updateRole(roleId, { name, description, keycloak_role })
        : createRole({
            name,
            description: description || undefined,
            keycloak_role: keycloak_role || undefined,
          }));
      client.setQueryData(authzKeys.role(role.id), role);
      return role;
    },
    invalidate: [authzKeys.roles],
    success: (role) => (editing ? t('common.saved') : t('roles.created', { name: role.name })),
    onSaved,
  });

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={editing ? t('roles.edit') : t('roles.create')}
      submitLabel={editing ? undefined : t('roles.createSubmit')}
    >
      {values ? (
        <>
          <TextInput
            label={t('roles.name')}
            value={values.name}
            onChange={(name) => setValues({ ...values, name })}
            maxLength={100}
            error={errors.name}
            isRequired
          />
          <TextAreaField
            label={t('roles.description')}
            value={values.description}
            onChange={(description) => setValues({ ...values, description })}
            rows={3}
            maxLength={1000}
            error={errors.description}
          />
          <TextInput
            label={t('roles.keycloakRole')}
            hint={t('roles.keycloakHint')}
            value={values.keycloak_role}
            onChange={(keycloak_role) => setValues({ ...values, keycloak_role })}
            maxLength={100}
            error={errors.keycloak_role}
          />
        </>
      ) : query.isError ? (
        <ProblemAlert error={query.error} onRetry={() => query.refetch()} />
      ) : (
        <Skeleton lines={4} />
      )}
    </FormModal>
  );
}
