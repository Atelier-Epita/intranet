import { getRouteApi } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { ArrowLeft, ArrowRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { publicCalendarUrl } from '../api/events';
import type { PublicEvent } from '../api/types';
import { CalendarSubscribe } from '../components/CalendarSubscribe';
import { EventList } from '../components/EventList';
import { Pagination } from '../components/Pagination';
import { PUBLIC_H1, PUBLIC_WRAP } from '../layouts/publicStyles';
import { type CursorState, hasPreviousPage, nextPage, previousPage } from '../lib/cursorTrail';
import { addDays, formatDay } from '../lib/dates';

const publicRoute = getRouteApi('/_public');

export interface EventsPageProps {
  today: string;
  from: string;
  days: string[];
  events: PublicEvent[];
  nextCursor?: string;
  error: boolean;
  cursor: CursorState;
  onPeriod: (from: string) => void;
  onCursor: (state: CursorState) => void;
}

export function EventsPage(props: EventsPageProps) {
  const { t, i18n } = useTranslation();
  const { settings } = publicRoute.useLoaderData();
  const { today, from, days, events, nextCursor, error, cursor, onPeriod, onCursor } = props;
  const last = days[days.length - 1] ?? from;

  return (
    <div className={`${PUBLIC_WRAP} py-12`} data-ui>
      <h1 className={PUBLIC_H1}>{t('events.title')}</h1>
      <p className="mt-2 text-md text-tertiary">{t('events.lead')}</p>
      <div
        className="my-5 flex flex-wrap items-center justify-between gap-3 border-secondary border-y py-3"
        data-ui
      >
        <Button
          color="secondary"
          size="md"
          iconLeading={ArrowLeft}
          onPress={() => onPeriod(addDays(from, -days.length))}
        >
          {t('events.previousPeriod')}
        </Button>
        <p className="m-0 font-semibold text-primary" aria-live="polite">
          {t('events.period', {
            from: formatDay(from, i18n.language),
            to: formatDay(last, i18n.language),
          })}
        </p>
        <Button
          color="secondary"
          size="md"
          iconTrailing={ArrowRight}
          onPress={() => onPeriod(addDays(from, days.length))}
        >
          {t('events.nextPeriod')}
        </Button>
      </div>
      {error ? (
        <p
          role="alert"
          className="rounded-xl bg-error-primary p-4 font-medium text-error-primary text-sm ring-1 ring-error_subtle"
        >
          {t('events.loadError')}
        </p>
      ) : (
        <EventList
          events={events}
          days={days}
          today={today}
          headingLevel="h2"
          siteName={(id) => settings?.sites.find((site) => site.id === id)?.name}
        />
      )}
      <Pagination
        hasPrevious={hasPreviousPage(cursor)}
        hasNext={Boolean(nextCursor)}
        onPrevious={() => onCursor(previousPage(cursor))}
        onNext={() => nextCursor && onCursor(nextPage(cursor, nextCursor))}
      />
      <section className="mt-10 border-secondary border-t pt-4" aria-labelledby="subscribe-title">
        <h2 id="subscribe-title" className="mb-2 font-semibold text-lg text-primary">
          {t('events.subscribeTitle')}
        </h2>
        <p className="mb-3 text-sm text-tertiary">{t('events.subscribeLead')}</p>
        <CalendarSubscribe url={publicCalendarUrl()} />
      </section>
    </div>
  );
}
