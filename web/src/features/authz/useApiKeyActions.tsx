import { type QueryKey, useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { ApiKey, CreatedApiKey } from '../../api/authzTypes';
import type { RowAction } from '../../components/data-table/DataTable';
import { AppModal } from '../../components/overlay/AppModal';
import { useConfirm, useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { SecretReveal } from '../../components/SecretReveal';
import { toast } from '../../components/toast';
import { keyState } from './apiKeys';

export interface ApiKeyActionsOptions {
  rotate: (id: string) => Promise<CreatedApiKey>;
  revoke: (id: string) => Promise<unknown>;
  /** List refreshed after a change. */
  queryKey: QueryKey;
  /** Project keys are changed without a toast and with a generic rotation button. */
  quiet?: boolean;
}

/** Rotation and revocation of the active keys of a list, and the modal showing a secret once. */
export function useApiKeyActions({ rotate, revoke, queryKey, quiet }: ApiKeyActionsOptions) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const confirmDelete = useConfirmDelete();
  const [secret, setSecret] = useState<CreatedApiKey | null>(null);

  /** Shows the secret of a created or rotated key and refreshes the list. */
  function reveal(key: CreatedApiKey) {
    setSecret(key);
    void client.invalidateQueries({ queryKey });
  }

  const rotation = useMutation({
    mutationFn: rotate,
    onSuccess: (key) => {
      if (!quiet) toast.success(t('apiKeys.rotated'));
      reveal(key);
    },
  });
  const revocation = useMutation({
    mutationFn: revoke,
    onSuccess: () => {
      if (!quiet) toast.success(t('apiKeys.revoked'));
      return client.invalidateQueries({ queryKey });
    },
  });

  const rowActions = (key: ApiKey): RowAction[] =>
    keyState(key) !== 'active'
      ? []
      : [
          {
            id: 'rotate',
            label: t('apiKeys.rotate'),
            onAction: async () => {
              const ok = await confirm({
                title: t('apiKeys.rotate'),
                description: t('apiKeys.rotateConfirm', { name: key.name }),
                confirmLabel: quiet ? undefined : t('apiKeys.rotate'),
              });
              if (ok) rotation.mutate(key.id);
            },
          },
          {
            id: 'revoke',
            label: t('apiKeys.revoke'),
            destructive: true,
            onAction: async () => {
              const label = t('apiKeys.revoke');
              const text = t('apiKeys.revokeConfirm', { name: key.name });
              if (await confirmDelete(label, text, label)) revocation.mutate(key.id);
            },
          },
        ];

  const secretModal = (
    <AppModal
      isOpen={secret !== null}
      onClose={() => setSecret(null)}
      title={t('apiKeys.secret')}
      description={secret?.name}
      footer={(close) => <Button onPress={close}>{t('apiKeys.secretDone')}</Button>}
    >
      {secret && <SecretReveal label={t('apiKeys.secret')} value={secret.key} />}
    </AppModal>
  );

  return { rowActions, reveal, secretModal, error: rotation.error ?? revocation.error };
}
