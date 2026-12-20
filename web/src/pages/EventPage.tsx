import { getRouteApi, Link } from '@tanstack/react-router';
import { ArrowLeft, Calendar, MarkerPin01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import type { PublicEventDetail } from '../api/types';
import { StatusBadge } from '../components/StatusBadge';
import { cx } from '../components/ui/utils/cx';
import { formatSlot, placeOf } from '../features/site/publicEvent';
import { CTA_SECONDARY, EYEBROW, PUBLIC_H1, PUBLIC_WRAP } from '../layouts/publicStyles';

const publicRoute = getRouteApi('/_public');

/** One public event: next occurrence (or "ended"), place, description. */
export function EventPage({ event }: { event: PublicEventDetail }) {
  const { t, i18n } = useTranslation();
  const { settings } = publicRoute.useLoaderData();
  const place = placeOf(event, settings);
  return (
    <article className={`${PUBLIC_WRAP} py-8 lg:py-12`} data-ui>
      <Link to="/events" className={`${EYEBROW} inline-flex items-center gap-2 hover:underline`}>
        <ArrowLeft className="size-4" aria-hidden="true" />
        {t('events.back')}
      </Link>
      <h1 className={cx(PUBLIC_H1, 'my-5 max-w-[24ch]')}>{event.title}</h1>
      <div className="flex flex-wrap gap-2">
        {!event.next && <StatusBadge tone="gray">{t('events.ended')}</StatusBadge>}
        {event.recurring && (
          <StatusBadge tone="blue" dot={false}>
            {t('events.recurring')}
          </StatusBadge>
        )}
        {event.external_guests_allowed && (
          <StatusBadge tone="success" dot={false}>
            {t('events.externalGuests')}
          </StatusBadge>
        )}
      </div>
      <dl className="mt-6 grid max-w-3xl gap-4 border-paper-line border-y py-5 sm:grid-cols-2">
        <div className="flex min-w-0 gap-3">
          <Calendar className="mt-0.5 size-5 shrink-0 text-ink-muted" aria-hidden="true" />
          <div className="min-w-0">
            <dt className="font-bold text-ink text-sm">
              {event.recurring ? t('events.nextOccurrence') : t('events.when')}
            </dt>
            <dd className="text-ink-muted first-letter:uppercase">
              {event.next
                ? formatSlot(event.next, event.all_day, i18n.language)
                : t('events.endedLead')}
            </dd>
          </div>
        </div>
        {place && (
          <div className="flex min-w-0 gap-3">
            <MarkerPin01 className="mt-0.5 size-5 shrink-0 text-ink-muted" aria-hidden="true" />
            <div className="min-w-0">
              <dt className="font-bold text-ink text-sm">{t('events.where')}</dt>
              <dd className="break-words text-ink-muted">{place}</dd>
            </div>
          </div>
        )}
      </dl>
      {event.description && (
        <p className="mt-6 max-w-3xl whitespace-pre-wrap break-words text-ink text-md">
          {event.description}
        </p>
      )}
      <div className="mt-8 flex flex-wrap gap-3">
        <Link to="/events" className={CTA_SECONDARY}>
          {t('events.back')}
        </Link>
        <Link to="/recruitment" className={CTA_SECONDARY}>
          {t('site.joinFromEvent')}
        </Link>
      </div>
    </article>
  );
}
