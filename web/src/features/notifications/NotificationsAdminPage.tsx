import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { listBroadcasts, sendBroadcast } from '../../api/notifications';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { Field } from '../../components/Field';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { serverFieldErrors } from '../../lib/forms';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { notificationKeys } from './queries';
import { WebhooksSection } from './WebhooksSection';

/** Administration: organisation webhooks and broadcasts, each shown to its permission holders. */
export function NotificationsAdminPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  return (
    <section aria-labelledby="notifications-admin-title">
      <h2 id="notifications-admin-title">{t('notifications.admin.title')}</h2>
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
  const client = useQueryClient();
  const pager = useCursorPagination();
  const [title, setTitle] = useState('');
  const [body, setBody] = useState('');
  const [link, setLink] = useState('');
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [sent, setSent] = useState(false);
  const query = useQuery({
    queryKey: [...notificationKeys.broadcasts, pager.cursor],
    queryFn: ({ signal }) => listBroadcasts({ cursor: pager.cursor }, signal),
    placeholderData: keepPreviousData,
  });
  const send = useMutation({
    mutationFn: sendBroadcast,
    onSuccess: () => {
      setTitle('');
      setBody('');
      setLink('');
      setSent(true);
      void client.invalidateQueries({ queryKey: notificationKeys.broadcasts });
    },
    onError: (err) => setErrors(serverFieldErrors(err)),
  });

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    setSent(false);
    const found: Record<string, string> = {};
    if (!title.trim()) found.title = 'required';
    if (!body.trim()) found.body = 'required';
    if (!validLink(link.trim())) found.link = 'invalid';
    setErrors(found);
    if (Object.keys(found).length > 0) return;
    send.mutate({ title: title.trim(), body: body.trim(), link: link.trim() || undefined });
  }

  return (
    <section className="section" aria-labelledby="broadcasts-title">
      <h2 id="broadcasts-title">{t('notifications.broadcasts.title')}</h2>
      <p className="muted">{t('notifications.broadcasts.lead')}</p>
      <form noValidate onSubmit={onSubmit}>
        <Field
          name="title"
          label={t('notifications.broadcasts.subject')}
          error={errors.title}
          required
        >
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              maxLength={200}
              value={title}
              onChange={(e) => setTitle(e.target.value)}
            />
          )}
        </Field>
        <Field name="body" label={t('notifications.broadcasts.body')} error={errors.body} required>
          {(a11y) => (
            <textarea
              {...a11y}
              className="input"
              rows={4}
              maxLength={4000}
              value={body}
              onChange={(e) => setBody(e.target.value)}
            />
          )}
        </Field>
        <Field
          name="link"
          label={t('notifications.broadcasts.link')}
          hint={t('notifications.broadcasts.linkHint')}
          error={errors.link}
        >
          {(a11y) => (
            <input
              {...a11y}
              className="input"
              maxLength={500}
              value={link}
              onChange={(e) => setLink(e.target.value)}
            />
          )}
        </Field>
        {send.error && Object.keys(errors).length === 0 ? (
          <ProblemAlert error={send.error} />
        ) : null}
        {sent && (
          <p className="success" role="status">
            {t('notifications.broadcasts.sent')}
          </p>
        )}
        <button type="submit" className="button button-primary" disabled={send.isPending}>
          {t('notifications.broadcasts.send')}
        </button>
      </form>
      <h3>{t('notifications.broadcasts.history')}</h3>
      <QueryState query={query}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('notifications.broadcasts.empty')}</p>
          ) : (
            <ul className="list-plain">
              {page.items.map((b) => (
                <li key={b.id}>
                  <strong>{b.title}</strong> —{' '}
                  <time dateTime={b.created_at}>{formatDateTime(b.created_at, i18n.language)}</time>
                  <p className="muted">{b.body}</p>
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
