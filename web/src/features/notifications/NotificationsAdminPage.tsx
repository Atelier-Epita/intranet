import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Send01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listBroadcasts, sendBroadcast } from '../../api/notifications';
import type { Broadcast } from '../../api/notificationTypes';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { AdminHeader } from '../admin/AdminLayout';
import { notificationKeys } from './queries';
import { WebhooksSection } from './WebhooksSection';

/** Administration: organisation webhooks and broadcasts, each shown to its permission holders. */
export function NotificationsAdminPage() {
  const { can } = useSession();
  return (
    <section aria-labelledby="admin-notifications-title" className="flex flex-col gap-10" data-ui>
      <AdminHeader section="notifications" />
      {can(Permissions.webhookManage) && <WebhooksSection scope="organization" />}
      {can(Permissions.broadcastSend) && <Broadcasts />}
    </section>
  );
}

/** Validates a broadcast link: empty or an intranet path. */
export function validLink(link: string): boolean {
  return link === '' || (/^\/[^/\\\s]/.test(link) && link.length <= 500) || link === '/';
}

function Broadcasts() {
  const { t, i18n } = useTranslation();
  const compose = useRouteOverlay('broadcast');
  const pager = useCursorPagination();
  const query = useQuery({
    queryKey: [...notificationKeys.broadcasts, pager.cursor],
    queryFn: ({ signal }) => listBroadcasts({ cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const columns: Column<Broadcast>[] = [
    {
      id: 'title',
      header: t('notifications.broadcasts.subject'),
      isRowHeader: true,
      cell: (b) => (
        <span className="flex max-w-xl flex-col">
          <span>{b.title}</span>
          <span className="line-clamp-2 whitespace-pre-line text-tertiary text-xs">{b.body}</span>
        </span>
      ),
    },
    {
      id: 'date',
      header: t('notifications.deliveries.date'),
      hideBelow: 'sm',
      cell: (b) => formatDateTime(b.created_at, i18n.language),
    },
  ];
  return (
    <section aria-labelledby="broadcasts-title" className="flex flex-col gap-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0 flex-1 basis-64">
          <h2 id="broadcasts-title" className="font-semibold text-lg text-primary">
            {t('notifications.broadcasts.title')}
          </h2>
          <p className="mt-1 text-sm text-tertiary">{t('notifications.broadcasts.lead')}</p>
        </div>
        <Button size="sm" iconLeading={Send01} onPress={() => compose.open()}>
          {t('notifications.broadcasts.new')}
        </Button>
      </div>
      <DataTable
        label={t('notifications.broadcasts.history')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(b) => b.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('notifications.broadcasts.empty')} />}
        pagination={pager.props(query.data?.next_cursor)}
      />
      {compose.isOpen && <BroadcastModal onClose={compose.close} />}
    </section>
  );
}

function BroadcastModal({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [title, setTitle] = useState('');
  const [body, setBody] = useState('');
  const [link, setLink] = useState('');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const send = useMutation({
    mutationFn: sendBroadcast,
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: notificationKeys.broadcasts });
      toast.success(t('notifications.broadcasts.sent'));
      onClose();
    },
  });
  const fieldErrors = mergeFieldErrors(errors, send.error);

  function submit() {
    const found: Record<string, string> = {};
    if (!title.trim()) found.title = 'required';
    if (!body.trim()) found.body = 'required';
    if (!validLink(link.trim())) found.link = 'invalid';
    setErrors(found);
    if (Object.keys(found).length > 0) return;
    send.mutate({ title: title.trim(), body: body.trim(), link: link.trim() || undefined });
  }

  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('notifications.broadcasts.new')}
      description={t('notifications.broadcasts.lead')}
      onSubmit={submit}
      isSubmitting={send.isPending}
      error={send.error}
      submitLabel={t('notifications.broadcasts.send')}
    >
      <TextInput
        label={t('notifications.broadcasts.subject')}
        value={title}
        onChange={setTitle}
        maxLength={200}
        error={fieldErrors.title}
        isRequired
      />
      <TextAreaField
        label={t('notifications.broadcasts.body')}
        value={body}
        onChange={setBody}
        rows={5}
        maxLength={4000}
        error={fieldErrors.body}
        isRequired
      />
      <TextInput
        label={t('notifications.broadcasts.link')}
        hint={t('notifications.broadcasts.linkHint')}
        value={link}
        onChange={setLink}
        maxLength={500}
        error={fieldErrors.link}
      />
    </FormModal>
  );
}
