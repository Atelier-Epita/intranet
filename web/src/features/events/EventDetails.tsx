import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import type { CalEvent } from '../../api/eventTypes';
import { addDays, formatDate, formatDateTime } from '../../lib/dates';
import { isoToZoned } from '../../lib/zonedTime';
import { useSites } from '../members/queries';
import styles from './Events.module.css';
import { ItemName, MemberName, RoleName } from './labels';
import { parseRecurrence, recurrenceSummary } from './rrule';

/** Localised period of an event (all-day ends are exclusive). */
export function eventPeriod(
  e: Pick<CalEvent, 'starts_at' | 'ends_at' | 'all_day' | 'timezone'>,
  locale: string,
): string {
  if (e.all_day) {
    const first = isoToZoned(e.starts_at, e.timezone).slice(0, 10);
    const last = addDays(isoToZoned(e.ends_at, e.timezone).slice(0, 10), -1);
    const from = formatDate(first, locale);
    return first === last ? from : `${from} – ${formatDate(last, locale)}`;
  }
  return `${formatDateTime(e.starts_at, locale, e.timezone)} – ${formatDateTime(e.ends_at, locale, e.timezone)}`;
}

/** Description list of an event; busy (redacted) events only show the slot. */
export function EventDetails({ event: e }: { event: CalEvent }) {
  const { t, i18n } = useTranslation();
  const locale = i18n.language;
  const sites = useSites();
  const site = sites.data?.find((s) => s.id === e.site_id)?.name ?? e.site_id;
  const recurrence = parseRecurrence(e.recurrence?.rrule, e.recurrence?.exdates, e.timezone);
  const invitees = e.invitees ?? {};
  const hasInvitees =
    (invitees.user_ids?.length ?? 0) +
      (invitees.role_ids?.length ?? 0) +
      (invitees.project_role_ids?.length ?? 0) >
    0;

  return (
    <dl className="dl">
      <dt>{t('eventsApp.fields.when')}</dt>
      <dd>
        {eventPeriod(e, locale)} <span className="muted">({e.timezone})</span>
      </dd>
      {recurrence.freq !== 'none' && (
        <>
          <dt>{t('eventsApp.recurrence.title')}</dt>
          <dd>
            {recurrenceSummary(recurrence, t, locale)}
            {recurrence.exdates.length > 0 && (
              <>
                {' '}
                <span className="muted">
                  {t('eventsApp.recurrence.exceptionsCount', { count: recurrence.exdates.length })}
                </span>
              </>
            )}
          </dd>
        </>
      )}
      <dt>{t('eventsApp.fields.site')}</dt>
      <dd>{site}</dd>
      <dt>{t('eventsApp.fields.location')}</dt>
      <dd>{e.location || '—'}</dd>
      <dt>{t('eventsApp.fields.items')}</dt>
      <dd>
        {e.item_ids.length === 0 ? (
          '—'
        ) : (
          <ul className="list-plain">
            {e.item_ids.map((id) => (
              <li key={id}>
                <ItemName id={id} />
              </li>
            ))}
          </ul>
        )}
      </dd>
      {!e.busy && (
        <>
          <dt>{t('eventsApp.fields.description')}</dt>
          <dd className={styles.prewrap}>{e.description || '—'}</dd>
          <dt>{t('eventsApp.fields.project')}</dt>
          <dd>
            {e.project_id ? (
              <Link to="/app/projects">
                <code>{e.project_id}</code>
              </Link>
            ) : (
              '—'
            )}
          </dd>
          <dt>{t('eventsApp.fields.externalGuests')}</dt>
          <dd>{e.external_guests_allowed ? t('eventsApp.yes') : t('eventsApp.no')}</dd>
          <dt>{t('eventsApp.fields.visibility')}</dt>
          <dd>{t(`eventsApp.visibility.${e.visibility}`)}</dd>
          {e.visibility === 'private' && (
            <>
              <dt>{t('eventsApp.invitees.title')}</dt>
              <dd>
                {!hasInvitees && !e.invite_read_private_holders && t('eventsApp.invitees.none')}
                <InviteeList ids={invitees.user_ids} kind="member" />
                <InviteeList ids={invitees.role_ids} kind="role" />
                <InviteeList ids={invitees.project_role_ids} kind="role" projectId={e.project_id} />
                {e.invite_read_private_holders && <p>{t('eventsApp.fields.inviteHolders')}</p>}
                {e.show_as_busy && <p className="muted">{t('eventsApp.fields.showAsBusy')}</p>}
              </dd>
            </>
          )}
          <dt>{t('eventsApp.fields.createdBy')}</dt>
          <dd>
            <MemberName id={e.created_by} /> ·{' '}
            <span className="muted">{formatDateTime(e.created_at, locale)}</span>
          </dd>
        </>
      )}
    </dl>
  );
}

interface InviteeListProps {
  ids?: string[];
  kind: 'member' | 'role';
  /** Project of the listed project roles. */
  projectId?: string;
}

function InviteeList({ ids, kind, projectId }: InviteeListProps) {
  if (!ids?.length) return null;
  return (
    <ul className="list-plain">
      {ids.map((id) => (
        <li key={id}>
          {kind === 'member' ? <MemberName id={id} /> : <RoleName id={id} projectId={projectId} />}
        </li>
      ))}
    </ul>
  );
}
