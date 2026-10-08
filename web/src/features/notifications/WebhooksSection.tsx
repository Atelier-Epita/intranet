import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Plus } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { deleteWebhook, listWebhooks, testWebhook, updateWebhook } from '../../api/notifications';
import type { Webhook, WebhookScope } from '../../api/notificationTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { AppModal } from '../../components/overlay/AppModal';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { SecretReveal } from '../../components/SecretReveal';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { DeliveryLog } from './DeliveryLog';
import { notificationKeys } from './queries';
import { WebhookFormModal } from './WebhookForm';

/** Webhooks of the user or of the organisation: creation, test, activation, secret, log. */
export function WebhooksSection({ scope }: { scope: WebhookScope }) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const pager = useCursorPagination();
  const [creating, setCreating] = useState(false);
  const [secret, setSecret] = useState<Webhook | null>(null);
  const [logOf, setLogOf] = useState<Webhook | null>(null);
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
      else toast.success(t('common.saved'));
      void refresh();
    },
  });
  const remove = useMutation({
    mutationFn: deleteWebhook,
    onSuccess: () => {
      toast.success(t('notifications.webhooks.deleted'));
      return refresh();
    },
  });
  const test = useMutation({
    mutationFn: testWebhook,
    onSuccess: (r) => {
      if (r.status === 'sent') toast.success(t('notifications.webhooks.testSent'));
      else toast.error(t('notifications.webhooks.testFailed', { error: r.error ?? '' }));
      void refresh();
    },
  });
  const org = scope === 'organization';
  const error = update.error ?? remove.error ?? test.error;

  async function onRotate(w: Webhook) {
    const ok = await confirm({
      title: t('notifications.webhooks.rotate'),
      description: t('notifications.webhooks.rotateConfirm', { name: w.name }),
      confirmLabel: t('notifications.webhooks.rotate'),
    });
    if (ok) update.mutate({ id: w.id, rotate_secret: true });
  }

  async function onDelete(w: Webhook) {
    const ok = await confirm({
      title: t('notifications.webhooks.delete'),
      description: t('notifications.webhooks.deleteConfirm', { name: w.name }),
      confirmLabel: t('notifications.webhooks.delete'),
      destructive: true,
    });
    if (ok) remove.mutate(w.id);
  }

  const columns: Column<Webhook>[] = [
    {
      id: 'name',
      header: t('notifications.webhooks.name'),
      isRowHeader: true,
      cell: (w) => (
        <span className="flex flex-col">
          <span>{w.name}</span>
          <span className="text-tertiary text-xs">
            {t(`notifications.webhooks.kinds.${w.kind}`)}
          </span>
        </span>
      ),
    },
    {
      id: 'state',
      header: t('notifications.deliveries.state'),
      cell: (w) => (
        <StatusBadge tone={w.active ? 'success' : 'gray'}>
          {t(w.active ? 'notifications.webhooks.active' : 'notifications.webhooks.inactive')}
        </StatusBadge>
      ),
    },
    {
      id: 'url',
      header: t('notifications.webhooks.url'),
      hideBelow: 'lg',
      cell: (w) => <code className="break-all text-xs">{w.url_hint}</code>,
    },
    {
      id: 'last',
      header: t('notifications.webhooks.lastStatus'),
      hideBelow: 'md',
      cell: (w) => (
        <span className="flex flex-col">
          <span>
            {w.last_attempt_at
              ? `${formatDateTime(w.last_attempt_at, i18n.language)} (${w.last_status ?? ''})`
              : t('notifications.webhooks.never')}
          </span>
          {w.failure_count > 0 && (
            <span className="text-error-primary text-xs">
              {t('notifications.webhooks.failures')} : {w.failure_count}
            </span>
          )}
        </span>
      ),
    },
  ];

  return (
    <section aria-labelledby={`webhooks-${scope}`} className="flex flex-col gap-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0 flex-1 basis-64">
          <h2 id={`webhooks-${scope}`} className="font-semibold text-lg text-primary">
            {t(org ? 'notifications.webhooks.orgTitle' : 'notifications.webhooks.title')}
          </h2>
          <p className="mt-1 text-sm text-tertiary">
            {t(org ? 'notifications.webhooks.orgLead' : 'notifications.webhooks.lead')}
          </p>
        </div>
        <Button size="sm" iconLeading={Plus} onPress={() => setCreating(true)}>
          {t('notifications.webhooks.create')}
        </Button>
      </div>
      {error ? <ProblemAlert error={error} /> : null}
      <DataTable
        label={t(org ? 'notifications.webhooks.orgTitle' : 'notifications.webhooks.title')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(w) => w.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('notifications.webhooks.empty')} />}
        rowActions={(w) => [
          {
            id: 'test',
            label: t('notifications.webhooks.test'),
            onAction: () => test.mutate(w.id),
          },
          {
            id: 'toggle',
            label: t(w.active ? 'notifications.webhooks.disable' : 'notifications.webhooks.enable'),
            onAction: () => update.mutate({ id: w.id, active: !w.active }),
          },
          { id: 'log', label: t('notifications.webhooks.deliveries'), onAction: () => setLogOf(w) },
          ...(w.kind === 'webhook'
            ? [
                {
                  id: 'rotate',
                  label: t('notifications.webhooks.rotate'),
                  onAction: () => void onRotate(w),
                },
              ]
            : []),
          {
            id: 'delete',
            label: t('notifications.webhooks.delete'),
            destructive: true,
            onAction: () => void onDelete(w),
          },
        ]}
        pagination={pager.props(query.data?.next_cursor)}
      />
      {creating && (
        <WebhookFormModal
          scope={scope}
          onClose={() => setCreating(false)}
          onCreated={(w) => {
            setCreating(false);
            if (w.secret) setSecret(w);
            else toast.success(t('notifications.webhooks.created'));
            void refresh();
          }}
        />
      )}
      <AppModal
        isOpen={secret !== null}
        onOpenChange={(open) => !open && setSecret(null)}
        title={t('notifications.webhooks.secret')}
        description={secret && t('notifications.webhooks.secretFor', { name: secret.name })}
        isDismissable={false}
        footer={(close) => (
          <Button onPress={close}>{t('notifications.webhooks.secretDone')}</Button>
        )}
      >
        {secret?.secret && (
          <SecretReveal label={t('notifications.webhooks.secret')} value={secret.secret} />
        )}
      </AppModal>
      <AppModal
        isOpen={logOf !== null}
        onOpenChange={(open) => !open && setLogOf(null)}
        title={t('notifications.deliveries.title')}
        description={logOf?.name}
        size="lg"
      >
        {logOf && <DeliveryLog webhook={logOf.id} />}
      </AppModal>
    </section>
  );
}
