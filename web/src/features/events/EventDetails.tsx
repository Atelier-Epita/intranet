import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { CalEvent } from '../../api/eventTypes';
import { getProject } from '../../api/projects';
import { useSession } from '../../app/SessionContext';
import { StatusBadge } from '../../components/StatusBadge';
import { addDays, formatDate, formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { isoToZoned } from '../../lib/zonedTime';
import { useSites } from '../members/queries';
import { projectKeys } from '../projects/queries';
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

function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="grid gap-1 py-3 sm:grid-cols-[11rem_minmax(0,1fr)] sm:gap-4">
      <dt className="font-medium text-sm text-tertiary">{label}</dt>
      <dd className="min-w-0 break-words text-primary text-sm">{children}</dd>
    </div>
  );
}

/** Name of the linked project (link to its panel), falling back to its ID. */
function ProjectLink({ id }: { id: string }) {
  const { can } = useSession();
  const query = useQuery({
    queryKey: projectKeys.detail(id),
    queryFn: ({ signal }) => getProject(id, signal),
    enabled: can(Permissions.projectsRead) || can(Permissions.projectsCreate),
    retry: false,
    staleTime: 5 * 60_000,
  });
  return (
    <Link
      to="/app/projects"
      search={{ panel: 'project', id }}
      className="font-medium text-brand-secondary underline-offset-4 hover:underline"
    >
      {query.data?.name ?? <code>{id}</code>}
    </Link>
  );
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
    <dl className="divide-y divide-secondary" data-ui>
      <Row label={t('eventsApp.fields.when')}>
        {eventPeriod(e, locale)} <span className="text-tertiary">({e.timezone})</span>
      </Row>
      {recurrence.freq !== 'none' && (
        <Row label={t('eventsApp.recurrence.title')}>
          {recurrenceSummary(recurrence, t, locale)}
          {recurrence.exdates.length > 0 && (
            <span className="text-tertiary">
              {' '}
              {t('eventsApp.recurrence.exceptionsCount', { count: recurrence.exdates.length })}
            </span>
          )}
        </Row>
      )}
      <Row label={t('eventsApp.fields.site')}>{site}</Row>
      <Row label={t('eventsApp.fields.location')}>{e.location || '—'}</Row>
      <Row label={t('eventsApp.fields.items')}>
        {e.item_ids.length === 0 ? (
          '—'
        ) : (
          <ul className="flex flex-col gap-1">
            {e.item_ids.map((id) => (
              <li key={id}>
                <ItemName id={id} />
              </li>
            ))}
          </ul>
        )}
      </Row>
      {!e.busy && (
        <>
          <Row label={t('eventsApp.fields.description')}>
            <span className="whitespace-pre-wrap">{e.description || '—'}</span>
          </Row>
          <Row label={t('eventsApp.fields.project')}>
            {e.project_id ? <ProjectLink id={e.project_id} /> : '—'}
          </Row>
          <Row label={t('eventsApp.fields.externalGuests')}>
            {e.external_guests_allowed ? t('eventsApp.yes') : t('eventsApp.no')}
          </Row>
          <Row label={t('eventsApp.fields.visibility')}>
            <StatusBadge tone={e.visibility === 'public' ? 'success' : 'gray'}>
              {t(`eventsApp.visibility.${e.visibility}`)}
            </StatusBadge>
          </Row>
          {e.visibility === 'private' && (
            <Row label={t('eventsApp.invitees.title')}>
              {!hasInvitees && !e.invite_read_private_holders && t('eventsApp.invitees.none')}
              <InviteeList ids={invitees.user_ids} kind="member" />
              <InviteeList ids={invitees.role_ids} kind="role" />
              <InviteeList ids={invitees.project_role_ids} kind="role" projectId={e.project_id} />
              {e.invite_read_private_holders && <p>{t('eventsApp.fields.inviteHolders')}</p>}
              {e.show_as_busy && (
                <p className="text-tertiary">{t('eventsApp.fields.showAsBusy')}</p>
              )}
            </Row>
          )}
          <Row label={t('eventsApp.fields.createdBy')}>
            <MemberName id={e.created_by} /> ·{' '}
            <span className="text-tertiary">{formatDateTime(e.created_at, locale)}</span>
          </Row>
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
    <ul className="mb-1 flex flex-wrap gap-1.5">
      {ids.map((id) => (
        <li key={id}>
          <StatusBadge dot={false} tone={kind === 'member' ? 'blue' : 'brand'}>
            {kind === 'member' ? (
              <MemberName id={id} />
            ) : (
              <RoleName id={id} projectId={projectId} />
            )}
          </StatusBadge>
        </li>
      ))}
    </ul>
  );
}
