import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listMyApiKeys, revokeMyApiKey, rotateMyApiKey } from '../../api/authz';
import type { CreatedApiKey } from '../../api/authzTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Pagination } from '../../components/Pagination';
import { SecretReveal } from '../../components/SecretReveal';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { ApiKeyTable } from '../authz/ApiKeyTable';
import { authzKeys } from '../authz/queries';
import { ApiKeyForm } from './ApiKeyForm';

/** The caller's API keys: creation, rotation and revocation; secrets are shown once. */
export function ApiKeysSection() {
  const { t } = useTranslation();
  const client = useQueryClient();
  const pager = useCursorPagination();
  const [creating, setCreating] = useState(false);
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
      void refresh();
    },
  });
  const revoke = useMutation({ mutationFn: revokeMyApiKey, onSuccess: refresh });

  return (
    <section className="section" aria-labelledby="keys-title">
      <div className="page-header">
        <h2 id="keys-title">{t('apiKeys.title')}</h2>
        {!creating && (
          <button type="button" className="button" onClick={() => setCreating(true)}>
            {t('apiKeys.create')}
          </button>
        )}
      </div>
      <p className="muted">{t('apiKeys.lead')}</p>
      {secret && (
        <div className="success" role="status">
          <p>{t('apiKeys.secretFor', { name: secret.name })}</p>
          <SecretReveal label={t('apiKeys.secret')} value={secret.key} />
          <button type="button" className="button" onClick={() => setSecret(null)}>
            {t('apiKeys.secretDone')}
          </button>
        </div>
      )}
      {creating && (
        <ApiKeyForm
          onCancel={() => setCreating(false)}
          onCreated={(key) => {
            setCreating(false);
            setSecret(key);
            void refresh();
          }}
        />
      )}
      {(rotate.error ?? revoke.error) ? (
        <ProblemAlert error={rotate.error ?? revoke.error} />
      ) : null}
      <QueryState query={query}>
        {(page) => (
          <ApiKeyTable
            keys={page.items}
            actions={(key) => (
              <div className="actions">
                <ConfirmAction
                  label={t('apiKeys.rotate')}
                  message={t('apiKeys.rotateConfirm', { name: key.name })}
                  onConfirm={() => rotate.mutateAsync(key.id).catch(() => undefined)}
                />
                <ConfirmAction
                  danger
                  label={t('apiKeys.revoke')}
                  message={t('apiKeys.revokeConfirm', { name: key.name })}
                  onConfirm={() => revoke.mutateAsync(key.id).catch(() => undefined)}
                />
              </div>
            )}
          />
        )}
      </QueryState>
      {query.data && <Pagination {...pager.props(query.data.next_cursor)} />}
    </section>
  );
}
