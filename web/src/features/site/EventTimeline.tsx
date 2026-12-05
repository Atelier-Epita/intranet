import { useRouter } from '@tanstack/react-router';
import { lazy, Suspense, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { PublicEvent, PublicSettings } from '../../api/types';
import { AppModal } from '../../components/overlay/AppModal';
import { EYEBROW } from '../../layouts/publicStyles';
import { formatTime, isoDay } from '../../lib/dates';

const EventDialog = lazy(() => import('../events/calendar/PublicEventDialog'));

/** Events shown per day on tall screens; the rest opens from the day. */
const PER_DAY = 2;

const moreClass =
  'mt-1 min-h-6 cursor-pointer text-ink text-xs underline underline-offset-4 outline-focus-ring focus-visible:outline-2';

export interface EventTimelineProps {
  days: string[];
  events: PublicEvent[];
  sites: PublicSettings['sites'];
  error: boolean;
}

/** Upcoming public events laid out on a line of days, with a local site filter. */
export function EventTimeline({ days, events, sites, error }: EventTimelineProps) {
  const { t, i18n } = useTranslation();
  const router = useRouter();
  const [site, setSite] = useState('');
  const [selected, setSelected] = useState<PublicEvent | null>(null);
  const [openDay, setOpenDay] = useState('');
  const siteName = (id: string) => sites.find((item) => item.id === id)?.name;
  const visible = events.filter((event) => !event.busy && (!site || event.site_id === site));
  // Events started before the first day (multi-day) are pinned to it.
  const dayOf = (event: PublicEvent) => {
    const day = isoDay(new Date(event.starts_at));
    return days[0] && day < days[0] ? days[0] : day;
  };
  const label = (day: string) =>
    new Intl.DateTimeFormat(i18n.language, {
      timeZone: 'UTC',
      weekday: 'short',
      day: 'numeric',
      month: 'short',
    }).format(new Date(`${day}T12:00:00Z`));

  return (
    <section aria-labelledby="agenda-title" className="min-w-0">
      <div className="flex flex-wrap items-center gap-x-5 gap-y-2">
        <h2 id="agenda-title" className={EYEBROW}>
          {t('site.agendaTitle')}
        </h2>
        {sites.length > 1 && (
          <fieldset className="m-0 flex min-w-0 flex-wrap gap-1 border-0 p-0">
            <legend className="sr-only">{t('site.filterSite')}</legend>
            {[{ id: '', name: t('site.allSites') }, ...sites].map((item) => (
              <button
                type="button"
                key={item.id}
                aria-pressed={site === item.id}
                onClick={() => setSite(item.id)}
                className="min-h-7 cursor-pointer rounded border border-paper-line px-2 text-ink text-xs outline-focus-ring hover:border-ink focus-visible:outline-2 aria-pressed:border-ink aria-pressed:bg-ink aria-pressed:font-bold aria-pressed:text-paper"
              >
                {item.name}
              </button>
            ))}
          </fieldset>
        )}
      </div>

      {error ? (
        <div
          role="alert"
          className="mt-3 flex flex-wrap items-center gap-3 rounded-lg border border-paper-line p-3 text-sm"
        >
          <span className="text-error-primary">{t('site.eventsError')}</span>
          <button
            type="button"
            onClick={() => void router.invalidate()}
            className="min-h-7 cursor-pointer font-bold text-ink underline underline-offset-4"
          >
            {t('site.retry')}
          </button>
        </div>
      ) : visible.length === 0 ? (
        <p className="mt-3 rounded-lg border border-paper-line border-dashed p-3 text-ink-muted text-sm">
          {t('site.noEvents')}
        </p>
      ) : (
        <ol className="mt-4 grid lg:grid-cols-5">
          {days.map((day) => {
            const onDay = visible.filter((event) => dayOf(event) === day);
            return (
              <li
                key={day}
                className="relative min-w-0 border-paper-line pb-3 max-lg:border-l-2 max-lg:pl-4 lg:border-t-2 lg:pt-3 lg:pr-3 lg:pb-0"
              >
                <span
                  aria-hidden="true"
                  className={`absolute size-2.5 rounded-full border max-lg:top-1 max-lg:-left-1.5 lg:-top-1.5 lg:left-0 ${day === days[0] ? 'border-brand-500 bg-brand-500 ring-2 ring-brand-500' : onDay.length ? 'border-ink bg-ink' : 'border-ink-muted bg-paper'}`}
                />
                <p
                  className={`text-xs tabular-nums ${day === days[0] ? 'font-bold text-ink' : 'text-ink-muted'}`}
                >
                  {day === days[0] ? `${t('site.today')}, ${label(day)}` : label(day)}
                </p>
                {onDay.slice(0, PER_DAY).map((event, index) => (
                  <button
                    key={`${event.id}-${event.starts_at}`}
                    type="button"
                    onClick={() => setSelected(event)}
                    className={`mt-1 block w-full cursor-pointer rounded-lg border border-paper-line bg-paper px-2 py-1 text-left text-ink outline-focus-ring hover:border-ink focus-visible:outline-3 ${index ? 'home-extra' : ''}`}
                  >
                    <span className="block truncate font-bold text-sm">{event.title}</span>
                    <span className="block truncate text-ink-muted text-xs">
                      {[
                        event.all_day ? '' : formatTime(event.starts_at, i18n.language),
                        siteName(event.site_id),
                      ]
                        .filter(Boolean)
                        .join(', ')}
                    </span>
                  </button>
                ))}
                {onDay.length > PER_DAY && (
                  <button
                    type="button"
                    className={`home-more-tall ${moreClass}`}
                    onClick={() => setOpenDay(day)}
                  >
                    {t('site.more', { count: onDay.length - PER_DAY })}
                  </button>
                )}
                {onDay.length > 1 && (
                  <button
                    type="button"
                    className={`home-more-short ${moreClass}`}
                    onClick={() => setOpenDay(day)}
                  >
                    {t('site.more', { count: onDay.length - 1 })}
                  </button>
                )}
              </li>
            );
          })}
        </ol>
      )}
      <AppModal
        isOpen={openDay !== ''}
        onOpenChange={() => setOpenDay('')}
        title={openDay ? label(openDay) : ''}
      >
        <div className="flex flex-col gap-2">
          {visible
            .filter((event) => dayOf(event) === openDay)
            .map((event) => (
              <button
                key={`${event.id}-${event.starts_at}`}
                type="button"
                className="cursor-pointer rounded-lg border border-secondary p-3 text-left hover:bg-primary_hover"
                onClick={() => {
                  setOpenDay('');
                  setSelected(event);
                }}
              >
                <span className="block font-bold text-primary">{event.title}</span>
                <span className="block text-sm">
                  {[
                    event.all_day ? '' : formatTime(event.starts_at, i18n.language),
                    siteName(event.site_id),
                  ]
                    .filter(Boolean)
                    .join(', ')}
                </span>
              </button>
            ))}
        </div>
      </AppModal>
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
