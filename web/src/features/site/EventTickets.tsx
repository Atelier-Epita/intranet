import { Link } from '@tanstack/react-router';
import { ArrowRight, ArrowUpRight } from '@untitledui/icons';
import { lazy, Suspense, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { PublicEvent, PublicSettings } from '../../api/types';
import { EYEBROW, PUBLIC_H2, PUBLIC_WRAP, TEXT_LINK } from '../../layouts/publicStyles';
import { APP_TIME_ZONE, formatTime } from '../../lib/dates';

const EventDialog = lazy(() => import('../events/calendar/PublicEventDialog'));

/** Maximum number of tickets on the main page; the agenda lists the rest. */
const MAX_TICKETS = 6;

export interface EventTicketsProps {
  events: PublicEvent[];
  sites: PublicSettings['sites'];
  error: boolean;
}

/** Upcoming public events as ruled tickets, with a local site filter. */
export function EventTickets({ events, sites, error }: EventTicketsProps) {
  const { t, i18n } = useTranslation();
  const [site, setSite] = useState('');
  const [selected, setSelected] = useState<PublicEvent | null>(null);
  const siteName = (id: string) => sites.find((item) => item.id === id)?.name;
  const visible = events
    .filter((event) => !event.busy && (!site || event.site_id === site))
    .slice(0, MAX_TICKETS);
  const part = (options: Intl.DateTimeFormatOptions, iso: string) =>
    new Intl.DateTimeFormat(i18n.language, { ...options, timeZone: APP_TIME_ZONE }).format(
      new Date(iso),
    );

  return (
    <section
      id="agenda"
      className={`${PUBLIC_WRAP} scroll-mt-4 py-7`}
      aria-labelledby="agenda-title"
    >
      <div className="border-paper-line border-t pt-6">
        <div className="flex flex-col items-start justify-between gap-5 lg:flex-row lg:items-end">
          <div>
            <p className={EYEBROW}>{t('site.agendaEyebrow')}</p>
            <h2 id="agenda-title" className={`${PUBLIC_H2} mt-3`}>
              {t('site.agendaTitle')}
            </h2>
          </div>
          {sites.length > 1 && (
            <fieldset
              className="m-0 flex min-w-0 flex-wrap gap-1 border-0 p-0"
              aria-label={t('site.filterSite')}
            >
              {[{ id: '', name: t('site.allSites') }, ...sites].map((item) => (
                <button
                  type="button"
                  key={item.id}
                  aria-pressed={site === item.id}
                  onClick={() => setSite(item.id)}
                  className="cursor-pointer rounded border border-paper-line px-3 py-2 text-ink text-xs outline-focus-ring hover:border-ink focus-visible:outline-2 aria-pressed:border-brand-500 aria-pressed:bg-brand-500 aria-pressed:font-bold aria-pressed:text-[#222838]"
                >
                  {item.name}
                </button>
              ))}
            </fieldset>
          )}
        </div>
        <p className="mt-3 mb-5 text-ink-muted text-xs">{t('site.agendaNote')}</p>
        {error ? (
          <p role="alert" className="border border-paper-line p-4 text-error-primary text-sm">
            {t('site.eventsError')}
          </p>
        ) : visible.length === 0 ? (
          <p className="border border-paper-line border-dashed p-4 text-ink-muted text-sm">
            {t('site.noEvents')}
          </p>
        ) : (
          <ul className="grid gap-3 sm:grid-cols-2 sm:gap-4 xl:grid-cols-3">
            {visible.map((event) => (
              <li key={`${event.id}-${event.starts_at}`}>
                <button
                  type="button"
                  onClick={() => setSelected(event)}
                  className="group grid size-full min-h-28 cursor-pointer grid-cols-[4.5rem_1fr] border border-paper-line bg-paper text-left outline-focus-ring outline-offset-4 transition-[transform,box-shadow] hover:-translate-y-[3px] hover:shadow-[0_4px_0_var(--color-brand-500)] focus-visible:outline-3 motion-reduce:transition-none sm:min-h-33"
                >
                  <span className="flex flex-col items-center justify-center border-paper-line border-r bg-paper-soft px-2 py-4 text-ink text-xs">
                    <span>{part({ weekday: 'short' }, event.starts_at)}</span>
                    <strong className="font-bold text-[2.25rem] leading-[1.1]">
                      {part({ day: '2-digit' }, event.starts_at)}
                    </strong>
                    <span>{event.all_day ? '' : formatTime(event.starts_at, i18n.language)}</span>
                  </span>
                  <span className="flex flex-col gap-2 px-4 py-3 sm:p-4">
                    <small className="text-ink-muted text-xs">
                      {[siteName(event.site_id), event.location].filter(Boolean).join(' · ')}
                    </small>
                    <strong className="font-bold text-ink text-lg leading-tight">
                      {event.title}
                    </strong>
                    <span className="mt-auto flex items-center justify-between gap-2 text-ink text-xs">
                      {t('site.eventAction')} <ArrowUpRight className="size-4" aria-hidden="true" />
                    </span>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
        <p className="mt-6">
          <Link to="/events" className={TEXT_LINK}>
            {t('site.seeAgenda')} <ArrowRight aria-hidden="true" />
          </Link>
        </p>
      </div>
      {selected && (
        <Suspense fallback={null}>
          <EventDialog
            event={selected}
            siteName={siteName(selected.site_id)}
            onClose={() => setSelected(null)}
          />
        </Suspense>
      )}
    </section>
  );
}
