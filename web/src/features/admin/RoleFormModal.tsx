import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createRole, getRole, updateRole } from '../../api/authz';
import type { Role, RoleInput } from '../../api/authzTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { Skeleton } from '../../components/Skeleton';
import { toast } from '../../components/toast';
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
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: (v: Required<Omit<RoleInput, 'grants'>>) => {
      const body = {
        name: v.name.trim(),
        description: v.description.trim(),
        keycloak_role: v.keycloak_role.trim(),
      };
      return editing && roleId
        ? updateRole(roleId, body)
        : createRole({
            name: body.name,
            description: body.description || undefined,
            keycloak_role: body.keycloak_role || undefined,
          });
    },
    onSuccess: (role) => {
      client.setQueryData(authzKeys.role(role.id), role);
      void client.invalidateQueries({ queryKey: authzKeys.roles });
      toast.success(editing ? t('common.saved') : t('roles.created', { name: role.name }));
      onSaved(role);
    },
  });
  const fieldErrors = mergeFieldErrors(errors, mutation.error);

  function submit() {
    if (!values) return;
    const found = validateRole(values);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate(values);
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={editing ? t('roles.edit') : t('roles.create')}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={editing ? undefined : t('roles.createSubmit')}
    >
      {values ? (
        <>
          <TextInput
            label={t('roles.name')}
            value={values.name}
            onChange={(name) => setValues({ ...values, name })}
            maxLength={100}
            error={fieldErrors.name}
            isRequired
          />
          <TextAreaField
            label={t('roles.description')}
            value={values.description}
            onChange={(description) => setValues({ ...values, description })}
            rows={3}
            maxLength={1000}
            error={fieldErrors.description}
          />
          <TextInput
            label={t('roles.keycloakRole')}
            hint={t('roles.keycloakHint')}
            value={values.keycloak_role}
            onChange={(keycloak_role) => setValues({ ...values, keycloak_role })}
            maxLength={100}
            error={fieldErrors.keycloak_role}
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
