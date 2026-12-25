import { Button } from '@ui/base/buttons/button';
import { Send01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listBroadcasts, sendBroadcast } from '../../api/notifications';
import type { Broadcast } from '../../api/notificationTypes';
import { useSession } from '../../app/SessionContext';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FormModal } from '../../components/form/FormModal';
import { TextAreaField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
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
  const list = usePagedList(notificationKeys.broadcasts, {}, listBroadcasts, { limit: null });
  const columns: Column<Broadcast>[] = [
    {
      id: 'title',
      header: t('notifications.broadcasts.subject'),
      isRowHeader: true,
      cell: (b) => (
        <span className="flex max-w-xl flex-col">
          <span>{b.title}</span>
          <span className="text-tertiary line-clamp-2 text-xs whitespace-pre-line">{b.body}</span>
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
          <h2 id="broadcasts-title" className="text-primary text-lg font-semibold">
            {t('notifications.broadcasts.title')}
          </h2>
          <p className="text-tertiary mt-1 text-sm">{t('notifications.broadcasts.lead')}</p>
        </div>
        <Button size="sm" iconLeading={Send01} onPress={() => compose.open()}>
          {t('notifications.broadcasts.new')}
        </Button>
      </div>
      <DataTable
        label={t('notifications.broadcasts.history')}
        columns={columns}
        {...list}
        getRowId={(b) => b.id}
        empty={<EmptyState compact title={t('notifications.broadcasts.empty')} />}
      />
      {compose.isOpen && <BroadcastModal onClose={compose.close} />}
    </section>
  );
}

function BroadcastModal({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation();
  const [title, setTitle] = useState('');
  const [body, setBody] = useState('');
  const [link, setLink] = useState('');
  const { errors, modal } = useFormSave({
    validate: () => ({
      input: { title: title.trim(), body: body.trim(), link: link.trim() || undefined },
      errors: {
        title: title.trim() ? undefined : 'required',
        body: body.trim() ? undefined : 'required',
        link: validLink(link.trim()) ? undefined : 'invalid',
      },
    }),
    save: sendBroadcast,
    invalidate: [notificationKeys.broadcasts],
    success: t('notifications.broadcasts.sent'),
    onSaved: onClose,
  });

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('notifications.broadcasts.new')}
      description={t('notifications.broadcasts.lead')}
      submitLabel={t('notifications.broadcasts.send')}
    >
      <TextInput
        label={t('notifications.broadcasts.subject')}
        value={title}
        onChange={setTitle}
        maxLength={200}
        error={errors.title}
        isRequired
      />
      <TextAreaField
        label={t('notifications.broadcasts.body')}
        value={body}
        onChange={setBody}
        rows={5}
        maxLength={4000}
        error={errors.body}
        isRequired
      />
      <TextInput
        label={t('notifications.broadcasts.link')}
        hint={t('notifications.broadcasts.linkHint')}
        value={link}
        onChange={setLink}
        maxLength={500}
        error={errors.link}
      />
    </FormModal>
  );
}
