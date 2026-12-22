import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createMyApiKey } from '../../api/authz';
import type { Grant } from '../../api/authzTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { ApiKeyFormModal, type ApiKeyFormModalProps } from '../authz/ApiKeyForm';
import { GrantsEditor } from '../authz/GrantsEditor';
import { usePermissionCatalogue } from '../authz/queries';
import { useSites } from '../members/queries';

/** Creation of a personal key, with scopes limited to the caller's permissions. */
export function ApiKeyCreateModal(props: Pick<ApiKeyFormModalProps, 'onCreated' | 'onClose'>) {
  const { t } = useTranslation();
  const { can } = useSession();
  const catalogue = usePermissionCatalogue();
  const sites = useSites();
  const [grants, setGrants] = useState<Grant[]>([]);
  return (
    <ApiKeyFormModal
      {...props}
      description={t('apiKeys.lead')}
      grants={grants}
      create={createMyApiKey}
      success={t('apiKeys.created')}
    >
      {(errors) => (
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
                errors={errors}
              />
            )}
          </QueryState>
        </fieldset>
      )}
    </ApiKeyFormModal>
  );
}
