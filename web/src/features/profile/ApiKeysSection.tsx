import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listMyApiKeys, revokeMyApiKey, rotateMyApiKey } from '../../api/authz';
import type { ApiKey, CreatedApiKey } from '../../api/authzTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { AppModal } from '../../components/overlay/AppModal';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { SecretReveal } from '../../components/SecretReveal';
import { toast } from '../../components/toast';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { ApiKeysTable } from '../authz/ApiKeysTable';
import { authzKeys } from '../authz/queries';
import { ApiKeyFormModal } from './ApiKeyForm';

/** The caller's API keys: creation (modal), rotation and revocation; secrets are shown once. */
export function ApiKeysSection() {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const create = useRouteOverlay('api-key-new');
  const pager = useCursorPagination();
  const [secret, setSecret] = useState<CreatedApiKey | null>(null);
  const query = useQuery({
    queryKey: [...authzKeys.myKeys, pager.cursor],
    queryFn: ({ signal }) => listMyApiKeys({ cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const refresh = () => client.invalidateQueries({ queryKey: authzKeys.myKeys });
  const rotate = useMutation({
    mutationFn: rotateMyApiKey,
    onSuccess: (key) => {
      setSecret(key);
      toast.success(t('apiKeys.rotated'));
      void refresh();
    },
  });
  const revoke = useMutation({
    mutationFn: revokeMyApiKey,
    onSuccess: () => {
      toast.success(t('apiKeys.revoked'));
      return refresh();
    },
  });

  async function onRotate(key: ApiKey) {
    const ok = await confirm({
      title: t('apiKeys.rotate'),
      description: t('apiKeys.rotateConfirm', { name: key.name }),
      confirmLabel: t('apiKeys.rotate'),
    });
    if (ok) rotate.mutate(key.id);
  }

  async function onRevoke(key: ApiKey) {
    const ok = await confirm({
      title: t('apiKeys.revoke'),
      description: t('apiKeys.revokeConfirm', { name: key.name }),
      confirmLabel: t('apiKeys.revoke'),
      destructive: true,
    });
    if (ok) revoke.mutate(key.id);
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <p className="min-w-0 flex-1 basis-64 text-sm text-tertiary">{t('apiKeys.lead')}</p>
        <Button size="sm" iconLeading={Plus} onPress={() => create.open()}>
          {t('apiKeys.create')}
        </Button>
      </div>
      {(rotate.error ?? revoke.error) ? (
        <ProblemAlert error={rotate.error ?? revoke.error} />
      ) : null}
      <ApiKeysTable
        rows={query.data?.items}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        rowActions={(k) => [
          { id: 'rotate', label: t('apiKeys.rotate'), onAction: () => void onRotate(k) },
          {
            id: 'revoke',
            label: t('apiKeys.revoke'),
            destructive: true,
            onAction: () => void onRevoke(k),
          },
        ]}
        pagination={pager.props(query.data?.next_cursor)}
      />
      {create.isOpen && (
        <ApiKeyFormModal
          onClose={create.close}
          onCreated={(key) => {
            create.close();
            setSecret(key);
            toast.success(t('apiKeys.created'));
            void refresh();
          }}
        />
      )}
      <AppModal
        isOpen={secret !== null}
        onOpenChange={(open) => !open && setSecret(null)}
        title={t('apiKeys.secret')}
        description={secret?.name}
        isDismissable={false}
        footer={(close) => <Button onPress={close}>{t('apiKeys.secretDone')}</Button>}
      >
        {secret && <SecretReveal label={t('apiKeys.secret')} value={secret.key} />}
      </AppModal>
    </div>
  );
}
