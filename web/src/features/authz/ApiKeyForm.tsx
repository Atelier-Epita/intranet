import { type ReactNode, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { ApiKeyInput, CreatedApiKey, Grant } from '../../api/authzTypes';
import { DateField } from '../../components/form/DateField';
import type { FieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { parseCidrs } from './apiKeys';

export interface ApiKeyFormModalProps {
  description?: string;
  /** Scopes chosen in `children`. */
  grants: Grant[];
  create: (input: ApiKeyInput) => Promise<CreatedApiKey>;
  /** Toast of a created key; none by default. */
  success?: string;
  onCreated: (key: CreatedApiKey) => void;
  onClose: () => void;
  /** Scopes editor. */
  children: (errors: FieldErrors) => ReactNode;
}

/** API key creation: name, expiry, CIDR allow-list and scopes. */
export function ApiKeyFormModal(props: ApiKeyFormModalProps) {
  const { description, grants, create, success = null, onCreated, onClose, children } = props;
  const { t } = useTranslation();
  const [name, setName] = useState('');
  const [expires, setExpires] = useState('');
  const [cidrText, setCidrText] = useState('');
  const form = useFormSave({
    validate: () => {
      const errors: FieldErrors = {};
      if (!name.trim()) errors.name = 'required';
      else if (name.trim().length > 100) errors.name = 'max';
      const expiresAt = expires ? new Date(`${expires}T23:59:59`) : undefined;
      if (expiresAt && expiresAt.getTime() <= Date.now()) errors.expires_at = 'future';
      const { cidrs, error } = parseCidrs(cidrText);
      if (error) errors.allowed_cidrs = error;
      const input: ApiKeyInput = {
        name: name.trim(),
        grants,
        allowed_cidrs: cidrs.length ? cidrs : undefined,
        expires_at: errors.expires_at ? undefined : expiresAt?.toISOString(),
      };
      return { input, errors };
    },
    save: create,
    success,
    onSaved: onCreated,
  });
  const { errors } = form;

  return (
    <FormModal
      {...form.modal}
      onClose={onClose}
      title={t('apiKeys.create')}
      description={description}
      size="lg"
      submitLabel={t('apiKeys.createSubmit')}
    >
      <div className="grid gap-4 @md:grid-cols-2">
        <TextInput
          label={t('apiKeys.name')}
          value={name}
          onChange={setName}
          maxLength={100}
          error={errors.name}
          isRequired
        />
        <DateField
          label={t('apiKeys.expiresAt')}
          hint={t('apiKeys.expiresHint')}
          value={expires}
          onChange={setExpires}
          // The server reports an expiry that is not in the future as `past`.
          error={errors.expires_at === 'past' ? 'future' : errors.expires_at}
        />
      </div>
      <TextAreaField
        label={t('apiKeys.cidrs')}
        hint={t('apiKeys.cidrsHint')}
        rows={2}
        value={cidrText}
        onChange={setCidrText}
        error={errors.allowed_cidrs}
      />
      {children(errors)}
    </FormModal>
  );
}
