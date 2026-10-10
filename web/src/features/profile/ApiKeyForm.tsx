import { useMutation } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createMyApiKey } from '../../api/authz';
import type { CreatedApiKey, Grant } from '../../api/authzTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { DateField } from '../../components/form/DateField';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { serverFieldErrors } from '../../lib/forms';
import { parseCidrs } from '../authz/apiKeys';
import { GrantsEditor } from '../authz/GrantsEditor';
import { usePermissionCatalogue } from '../authz/queries';
import { useSites } from '../members/queries';

export interface ApiKeyFormModalProps {
  onCreated: (key: CreatedApiKey) => void;
  onClose: () => void;
}

/** Key creation: name, expiry, CIDR allow-list and scopes limited to the caller's permissions. */
export function ApiKeyFormModal({ onCreated, onClose }: ApiKeyFormModalProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const catalogue = usePermissionCatalogue();
  const sites = useSites();
  const [name, setName] = useState('');
  const [expires, setExpires] = useState('');
  const [cidrText, setCidrText] = useState('');
  const [grants, setGrants] = useState<Grant[]>([]);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({ mutationFn: createMyApiKey, onSuccess: onCreated });
  const server = serverFieldErrors(mutation.error);
  // The server reports an expiry that is not in the future as `past`.
  const fieldErrors = mergeFieldErrors(errors, mutation.error);
  if (server.expires_at === 'past') fieldErrors.expires_at = 'future';

  function submit() {
    const found: Record<string, string> = {};
    if (!name.trim()) found.name = 'required';
    else if (name.trim().length > 100) found.name = 'max';
    const expiresAt = expires ? new Date(`${expires}T23:59:59`) : undefined;
    if (expiresAt && expiresAt.getTime() <= Date.now()) found.expires_at = 'future';
    const { cidrs, error } = parseCidrs(cidrText);
    if (error) found.allowed_cidrs = error;
    setErrors(found);
    if (Object.keys(found).length > 0) return;
    mutation.reset();
    mutation.mutate({
      name: name.trim(),
      grants,
      allowed_cidrs: cidrs.length ? cidrs : undefined,
      expires_at: expiresAt?.toISOString(),
    });
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('apiKeys.create')}
      description={t('apiKeys.lead')}
      size="lg"
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={t('apiKeys.createSubmit')}
    >
      <div className="grid gap-4 sm:grid-cols-2">
        <TextInput
          label={t('apiKeys.name')}
          value={name}
          onChange={setName}
          maxLength={100}
          error={fieldErrors.name}
          isRequired
        />
        <DateField
          label={t('apiKeys.expiresAt')}
          hint={t('apiKeys.expiresHint')}
          value={expires}
          onChange={setExpires}
          error={fieldErrors.expires_at}
        />
      </div>
      <TextAreaField
        label={t('apiKeys.cidrs')}
        hint={t('apiKeys.cidrsHint')}
        rows={2}
        value={cidrText}
        onChange={setCidrText}
        error={fieldErrors.allowed_cidrs}
      />
      <fieldset className="flex flex-col gap-2">
        <legend className="font-medium text-secondary text-sm">{t('apiKeys.scopes')}</legend>
        <p className="text-sm text-tertiary">{t('apiKeys.scopesHint')}</p>
        <QueryState query={catalogue}>
          {(perms) => (
            <GrantsEditor
              value={grants}
              onChange={setGrants}
              permissions={perms.filter((p) => can(p.name))}
              sites={sites.data ?? []}
              errors={server}
            />
          )}
        </QueryState>
      </fieldset>
    </FormModal>
  );
}
