import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteWebhook, listWebhooks, testWebhook, updateWebhook } from '../../api/notifications';
import type { Webhook, WebhookScope, WebhookTestResult } from '../../api/notificationTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { ConfirmAction } from '../../components/ConfirmAction';
import { Pagination } from '../../components/Pagination';
import { SecretReveal } from '../../components/SecretReveal';
import { formatDateTime } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { DeliveryLog } from './DeliveryLog';
import { notificationKeys } from './queries';
import { WebhookForm } from './WebhookForm';

/** Webhooks of the user or of the organisation: creation, test, activation, secret rotation, log. */
export function WebhooksSection({ scope }: { scope: WebhookScope }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const pager = useCursorPagination();
  const [creating, setCreating] = useState(false);
  const [secret, setSecret] = useState<Webhook | null>(null);
  const [tested, setTested] = useState<WebhookTestResult | null>(null);
  const [logOf, setLogOf] = useState<string | null>(null);
  const query = useQuery({
    queryKey: [...notificationKeys.webhooks(scope), pager.cursor],
    queryFn: ({ signal }) => listWebhooks(scope, { cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const refresh = () => client.invalidateQueries({ queryKey: notificationKeys.webhooks(scope) });
  const update = useMutation({
    mutationFn: ({ id, ...patch }: { id: string; active?: boolean; rotate_secret?: boolean }) =>
      updateWebhook(id, patch),
    onSuccess: (w) => {
      if (w.secret) setSecret(w);
      void refresh();
    },
  });
  const remove = useMutation({ mutationFn: deleteWebhook, onSuccess: refresh });
  const test = useMutation({
    mutationFn: testWebhook,
    onSuccess: (r) => {
      setTested(r);
      void refresh();
    },
  });
  const org = scope === 'organization';
  const error = update.error ?? remove.error ?? test.error;

  return (
    <section className="section" aria-labelledby={`webhooks-${scope}`}>
      <div className="page-header">
        <h2 id={`webhooks-${scope}`}>
          {t(org ? 'notifications.webhooks.orgTitle' : 'notifications.webhooks.title')}
        </h2>
        {!creating && (
          <button type="button" className="button" onClick={() => setCreating(true)}>
            {t('notifications.webhooks.create')}
          </button>
        )}
      </div>
      <p className="muted">
        {t(org ? 'notifications.webhooks.orgLead' : 'notifications.webhooks.lead')}
      </p>
      {secret?.secret && (
        <div className="success" role="status">
          <p>{t('notifications.webhooks.secretFor', { name: secret.name })}</p>
          <SecretReveal label={t('notifications.webhooks.secret')} value={secret.secret} />
          <button type="button" className="button" onClick={() => setSecret(null)}>
            {t('notifications.webhooks.secretDone')}
          </button>
        </div>
      )}
      {tested && (
        <p className={tested.status === 'sent' ? 'success' : 'warning'} role="status">
          {tested.status === 'sent'
            ? t('notifications.webhooks.testSent')
            : t('notifications.webhooks.testFailed', { error: tested.error ?? '' })}
        </p>
      )}
      {creating && (
        <WebhookForm
          scope={scope}
          onCancel={() => setCreating(false)}
          onCreated={(w) => {
            setCreating(false);
            setSecret(w);
            void refresh();
          }}
        />
      )}
      {error ? <ProblemAlert error={error} /> : null}
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('notifications.webhooks.empty')}</p>
          ) : (
            <ul className="list-plain">
              {page.items.map((w) => (
                <li key={w.id} className="section">
                  <WebhookRow webhook={w} />
                  <div className="actions">
                    <button
                      type="button"
                      className="button button-small"
                      disabled={test.isPending}
                      onClick={() => test.mutate(w.id)}
                    >
                      {t('notifications.webhooks.test')}
                    </button>
                    <button
                      type="button"
                      className="button button-small"
                      onClick={() => update.mutate({ id: w.id, active: !w.active })}
                    >
                      {t(
                        w.active
                          ? 'notifications.webhooks.disable'
                          : 'notifications.webhooks.enable',
                      )}
                    </button>
                    <button
                      type="button"
                      className="button button-small"
                      onClick={() => setLogOf(logOf === w.id ? null : w.id)}
                    >
                      {t('notifications.webhooks.deliveries')}
                    </button>
                    {w.kind === 'webhook' && (
                      <ConfirmAction
                        label={t('notifications.webhooks.rotate')}
                        message={t('notifications.webhooks.rotateConfirm', { name: w.name })}
                        onConfirm={() =>
                          update
                            .mutateAsync({ id: w.id, rotate_secret: true })
                            .catch(() => undefined)
                        }
                      />
                    )}
                    <ConfirmAction
                      danger
                      label={t('notifications.webhooks.delete')}
                      message={t('notifications.webhooks.deleteConfirm', { name: w.name })}
                      onConfirm={() => remove.mutateAsync(w.id).catch(() => undefined)}
                    />
                  </div>
                  {logOf === w.id && <DeliveryLog webhook={w.id} />}
                </li>
              ))}
            </ul>
          )
        }
      </QueryState>
      {query.data && <Pagination {...pager.props(query.data.next_cursor)} />}
    </section>
  );
}

function WebhookRow({ webhook: w }: { webhook: Webhook }) {
  const { t, i18n } = useTranslation();
  return (
    <dl className="dl">
      <dt>{t('notifications.webhooks.name')}</dt>
      <dd>
        <strong>{w.name}</strong> — {t(`notifications.webhooks.kinds.${w.kind}`)}{' '}
        <span className={w.active ? 'badge' : 'badge badge-danger'}>
          {t(w.active ? 'notifications.webhooks.active' : 'notifications.webhooks.inactive')}
        </span>
      </dd>
      <dt>{t('notifications.webhooks.url')}</dt>
      <dd>
        <code>{w.url_hint}</code>
      </dd>
      <dt>{t('notifications.webhooks.lastStatus')}</dt>
      <dd>
        {w.last_attempt_at
          ? `${formatDateTime(w.last_attempt_at, i18n.language)} (${w.last_status ?? ''})`
          : t('notifications.webhooks.never')}
        {w.failure_count > 0 && ` — ${t('notifications.webhooks.failures')} : ${w.failure_count}`}
      </dd>
    </dl>
  );
}
