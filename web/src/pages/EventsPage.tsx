import { getRouteApi } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { publicCalendarUrl } from '../api/events';
import type { PublicEvent } from '../api/types';
import { CalendarSubscribe } from '../components/CalendarSubscribe';
import { EventList } from '../components/EventList';
import { Pagination } from '../components/Pagination';
import styles from '../layouts/Public.module.css';
import { type CursorState, hasPreviousPage, nextPage, previousPage } from '../lib/cursorTrail';
import { addDays, formatDay } from '../lib/dates';
import pageStyles from './EventsPage.module.css';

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
    <div className={`container ${styles.page}`}>
      <h1>{t('events.title')}</h1>
      <p className="muted">{t('events.lead')}</p>
      <div className={pageStyles.toolbar}>
        <button
          type="button"
          className="button"
          onClick={() => onPeriod(addDays(from, -days.length))}
        >
          <span aria-hidden="true">←</span> {t('events.previousPeriod')}
        </button>
        <p className={pageStyles.period} aria-live="polite">
          {t('events.period', {
            from: formatDay(from, i18n.language),
            to: formatDay(last, i18n.language),
          })}
        </p>
        <button
          type="button"
          className="button"
          onClick={() => onPeriod(addDays(from, days.length))}
        >
          {t('events.nextPeriod')} <span aria-hidden="true">→</span>
        </button>
      </div>
      {error ? (
        <p className="alert">{t('events.loadError')}</p>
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
      <section className={pageStyles.subscribe} aria-labelledby="subscribe-title">
        <h2 id="subscribe-title">{t('events.subscribeTitle')}</h2>
        <p className="muted">{t('events.subscribeLead')}</p>
        <CalendarSubscribe url={publicCalendarUrl()} />
      </section>
    </div>
  );
}
