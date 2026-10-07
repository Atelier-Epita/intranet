import { useTranslation } from 'react-i18next';
import type { RoleInput } from '../../api/authzTypes';
import { Field } from '../../components/Field';

/** Mirrors `roles.Input` validation. */
export function validateRole(v: RoleInput): Record<string, string> {
  const errors: Record<string, string> = {};
  if (!v.name.trim()) errors.name = 'required';
  else if (v.name.trim().length > 100) errors.name = 'max';
  if ((v.description ?? '').length > 1000) errors.description = 'max';
  if ((v.keycloak_role ?? '').length > 100) errors.keycloak_role = 'max';
  return errors;
}

export interface RoleFieldsProps {
  values: RoleInput;
  onChange: (values: RoleInput) => void;
  errors: Record<string, string>;
  disabled?: boolean;
}

export function RoleFields({ values, onChange, errors, disabled }: RoleFieldsProps) {
  const { t } = useTranslation();
  return (
    <div className="form-grid">
      <Field name="name" label={t('roles.name')} error={errors.name} required>
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            maxLength={100}
            required
            disabled={disabled}
            value={values.name}
            onChange={(e) => onChange({ ...values, name: e.target.value })}
          />
        )}
      </Field>
      <Field
        name="keycloak_role"
        label={t('roles.keycloakRole')}
        hint={t('roles.keycloakHint')}
        error={errors.keycloak_role}
      >
        {(a11y) => (
          <input
            {...a11y}
            className="input"
            maxLength={100}
            disabled={disabled}
            value={values.keycloak_role ?? ''}
            onChange={(e) => onChange({ ...values, keycloak_role: e.target.value })}
          />
        )}
      </Field>
      <Field name="description" label={t('roles.description')} error={errors.description}>
        {(a11y) => (
          <textarea
            {...a11y}
            className="input"
            rows={2}
            maxLength={1000}
            disabled={disabled}
            value={values.description ?? ''}
            onChange={(e) => onChange({ ...values, description: e.target.value })}
          />
        )}
      </Field>
    </div>
  );
}
