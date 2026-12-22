import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listMyApiKeys, revokeMyApiKey, rotateMyApiKey } from '../../api/authz';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { usePagedList } from '../../lib/usePagedList';
import { ApiKeysTable } from '../authz/ApiKeysTable';
import { authzKeys } from '../authz/queries';
import { useApiKeyActions } from '../authz/useApiKeyActions';
import { ApiKeyCreateModal } from './ApiKeyCreateModal';

/** The caller's API keys: creation (modal), rotation and revocation; secrets are shown once. */
export function ApiKeysSection() {
  const { t } = useTranslation();
  const create = useRouteOverlay('api-key-new');
  const list = usePagedList(authzKeys.myKeys, {}, listMyApiKeys, { limit: null });
  const keys = useApiKeyActions({
    rotate: rotateMyApiKey,
    revoke: revokeMyApiKey,
    queryKey: authzKeys.myKeys,
  });

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <p className="min-w-0 flex-1 basis-64 text-sm text-tertiary">{t('apiKeys.lead')}</p>
        <Button size="sm" iconLeading={Plus} onPress={() => create.open()}>
          {t('apiKeys.create')}
        </Button>
      </div>
      {keys.error && <ProblemAlert error={keys.error} />}
      <ApiKeysTable {...list} rowActions={keys.rowActions} />
      {create.isOpen && (
        <ApiKeyCreateModal
          onClose={create.close}
          onCreated={(key) => {
            create.close();
            keys.reveal(key);
          }}
        />
      )}
      {keys.secretModal}
    </div>
  );
}
