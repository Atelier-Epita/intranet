import { Link } from '@tanstack/react-router';
import { ArrowUpRight } from '@untitledui/icons';
import { lazy, Suspense, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { PublicEvent, PublicSettings } from '../../api/types';
import { APP_TIME_ZONE, formatTime } from '../../lib/dates';

const EventDialog = lazy(() => import('../events/calendar/PublicEventDialog'));

export interface NextEventProps {
  events: PublicEvent[];
  sites: PublicSettings['sites'];
  /** Instant of the page data (ISO), so server and browser agree. */
  now: string;
  /** Leads to the agenda; without it the card opens the event details. */
  toAgenda?: boolean;
}

const CARD =
  'flex w-full max-w-md cursor-pointer items-center gap-3 rounded-lg border-2 border-ink bg-paper px-4 py-2 text-left text-ink outline-focus-ring hover:bg-paper-soft focus-visible:outline-3 data-live:border-brand-500';

/** The public event happening now, otherwise the next one; nothing when there is none. */
export function NextEvent({ events, sites, now, toAgenda }: NextEventProps) {
  const { t, i18n } = useTranslation();
  const [open, setOpen] = useState(false);
  const at = Date.parse(now);
  const event = events
    .filter((item) => !item.busy && Date.parse(item.ends_at) > at)
    .sort((a, b) => Date.parse(a.starts_at) - Date.parse(b.starts_at))[0];
  if (!event) return null;

  const live = Date.parse(event.starts_at) <= at;
  const site = sites.find((item) => item.id === event.site_id)?.name;
  const day = new Intl.DateTimeFormat(i18n.language, {
    timeZone: APP_TIME_ZONE,
    weekday: 'long',
    day: 'numeric',
    month: 'long',
  }).format(new Date(live ? now : event.starts_at));
  const when = event.all_day
    ? day
    : live
      ? t('site.until', { time: formatTime(event.ends_at, i18n.language) })
      : `${day}, ${formatTime(event.starts_at, i18n.language)}`;

  const content = (
    <>
      <span className="min-w-0 flex-1">
        <span className="flex items-center gap-2 text-xs font-bold">
          {live && <span className="bg-brand-500 size-2.5 rounded-full" aria-hidden="true" />}
          {t(live ? 'site.liveNow' : 'site.nextUp')}
        </span>
        <span className="block truncate text-lg leading-tight font-bold">{event.title}</span>
        <span className="text-ink-muted block truncate text-sm">
          {[when, site].filter(Boolean).join(', ')}
        </span>
      </span>
      <ArrowUpRight className="size-5 shrink-0" aria-hidden="true" />
    </>
  );

  if (toAgenda) {
    return (
      <Link to="/events" data-live={live || undefined} className={CARD}>
        {content}
      </Link>
    );
  }

  return (
    <>
      <button
        type="button"
        onClick={() => setOpen(true)}
        data-live={live || undefined}
        className={CARD}
      >
        {content}
      </button>
      {open && (
        <Suspense fallback={null}>
          <EventDialog event={event} siteName={site} onClose={() => setOpen(false)} />
        </Suspense>
      )}
    </>
  );
}
