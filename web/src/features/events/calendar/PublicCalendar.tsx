import { Link } from '@tanstack/react-router';
import { lazy, Suspense, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { PublicEvent } from '../../../api/types';
import { EventList } from '../../../components/EventList';
import { eventIdOf } from '../../site/publicEvent';
import { type PublicCalendarSeed, usePublicCalendar } from './usePublicCalendar';

// Keep the calendar engine out of the public SSR path; retain readable events before hydration.
const Calendar = lazy(() => import('./EventCalendar').then((m) => ({ default: m.EventCalendar })));
const EventDialog = lazy(() => import('./PublicEventDialog'));

export interface PublicCalendarProps extends PublicCalendarSeed {
  today: string;
  preview?: boolean;
  siteName?: (id: string) => string | undefined;
}

/** Public calendar shared by the landing page and planning, with a server-rendered fallback. */
export function PublicCalendar(props: PublicCalendarProps) {
  const { t, i18n } = useTranslation();
  const [mounted, setMounted] = useState(false);
  const [selected, setSelected] = useState<PublicEvent | null>(null);
  const data = usePublicCalendar(props);
  useEffect(() => setMounted(true), []);
  const fallback = (
    <EventList
      events={props.events}
      days={props.days}
      today={props.today}
      siteName={props.siteName}
      renderTitle={(event) => (
        <Link
          to="/events/$eventId"
          params={{ eventId: eventIdOf(event.id) }}
          // Stretched over the event, so that all of it can be pressed.
          className="underline-offset-4 after:absolute after:inset-0 hover:underline"
        >
          {event.title}
        </Link>
      )}
    />
  );

  return (
    <div>
      {data.error && (
        <div
          role="alert"
          className="bg-error-primary text-error-primary mb-4 flex flex-wrap items-center gap-3 rounded-xl p-4 text-sm"
        >
          <p>{t('events.loadError')}</p>
          <button type="button" className="font-semibold underline" onClick={data.retry}>
            {t('common.retry')}
          </button>
        </div>
      )}
      {data.loading && (
        <p role="status" className="text-tertiary mb-3 text-sm">
          {t('common.loading')}
        </p>
      )}
      {mounted ? (
        <Suspense fallback={fallback}>
          <Calendar
            key={i18n.language}
            occurrences={data.events}
            initialDate={props.days[0] ?? props.today}
            preview={props.preview}
            onRangeChange={data.setRange}
            onOpenEvent={(id) =>
              setSelected(data.events.find((event) => event.id === id && !event.busy) ?? null)
            }
          />
        </Suspense>
      ) : (
        fallback
      )}
      {selected && (
        <Suspense fallback={null}>
          <EventDialog
            event={selected}
            siteName={props.siteName?.(selected.site_id)}
            onClose={() => setSelected(null)}
          />
        </Suspense>
      )}
    </div>
  );
}
