import { useTranslation } from 'react-i18next';
import type { PublicEvent } from '../api/types';
import { formatDay, formatTime, isoDay } from '../lib/dates';
import styles from './EventList.module.css';

export interface EventListProps {
  events: PublicEvent[];
  /** Days to display (YYYY-MM-DD); days without events show a placeholder. */
  days: string[];
  today: string;
  headingLevel?: 'h3' | 'h2';
}

/** Groups events by local day; multi-day events appear on each covered day. */
export function groupByDay(events: PublicEvent[], days: string[]): Map<string, PublicEvent[]> {
  const groups = new Map(days.map((d) => [d, [] as PublicEvent[]]));
  for (const event of events) {
    const startMs = Date.parse(event.starts_at);
    // End is exclusive: an event ending at midnight does not cover the next day.
    const endMs = Math.max(startMs, Date.parse(event.ends_at) - 1);
    const start = isoDay(new Date(startMs));
    const end = isoDay(new Date(endMs));
    for (const day of days) {
      if (day >= start && day <= end) groups.get(day)?.push(event);
    }
  }
  return groups;
}

/** Agenda-style list of public events grouped by day. */
export function EventList({ events, days, today, headingLevel = 'h3' }: EventListProps) {
  const { t, i18n } = useTranslation();
  const locale = i18n.language;
  const Heading = headingLevel;
  return (
    <ol className={styles.days}>
      {[...groupByDay(events, days)].map(([day, items]) => (
        <li key={day} className={styles.day}>
          <Heading className={styles.dayTitle}>
            {formatDay(day, locale)}
            {day === today && <span className={styles.today}>{t('events.today')}</span>}
          </Heading>
          {items.length === 0 ? (
            <p className="muted">{t('events.noEventDay')}</p>
          ) : (
            <ul className={styles.events}>
              {items.map((e) => (
                <li key={e.id} className={styles.event}>
                  <p className={styles.time}>
                    {e.all_day
                      ? t('events.allDay')
                      : t('events.timeRange', {
                          start: formatTime(e.starts_at, locale),
                          end: formatTime(e.ends_at, locale),
                        })}
                  </p>
                  <p className={styles.title}>{e.title}</p>
                  {e.location && <p className="muted">{e.location}</p>}
                  {e.external_guests_allowed && (
                    <p className={styles.badge}>{t('events.externalGuests')}</p>
                  )}
                </li>
              ))}
            </ul>
          )}
        </li>
      ))}
    </ol>
  );
}
