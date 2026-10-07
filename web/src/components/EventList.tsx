import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { formatDay, formatTime, isoDay } from '../lib/dates';
import styles from './EventList.module.css';

/** Fields of a public event or an occurrence needed by the planning. */
export interface PlanningEntry {
  id: string;
  title: string;
  starts_at: string;
  ends_at: string;
  all_day: boolean;
  site_id: string;
  location: string;
  external_guests_allowed: boolean;
  /** Private slot shown as reserved, without details. */
  busy?: boolean;
}

export interface EventListProps<T extends PlanningEntry> {
  events: T[];
  /** Days to display (YYYY-MM-DD); days without events show a placeholder. */
  days: string[];
  today: string;
  headingLevel?: 'h3' | 'h2';
  /** Site name of a site ID (the site is shown when provided). */
  siteName?: (id: string) => string | undefined;
  /** Title of a non-busy event (defaults to its plain title). */
  renderTitle?: (event: T) => ReactNode;
  /** Extra line under an event (badges). */
  renderExtra?: (event: T) => ReactNode;
  /** `grid` lays days out as columns (week), `list` stacks them (agenda). */
  layout?: 'grid' | 'list';
}

/** Groups events by local day; multi-day events appear on each covered day. */
export function groupByDay<T extends PlanningEntry>(events: T[], days: string[]): Map<string, T[]> {
  const groups = new Map(days.map((d) => [d, [] as T[]]));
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

/** Agenda-style list of events grouped by day; busy slots show as "Réservé". */
export function EventList<T extends PlanningEntry>(props: EventListProps<T>) {
  const { events, days, today, headingLevel = 'h3', siteName, renderTitle, renderExtra } = props;
  const { t, i18n } = useTranslation();
  const locale = i18n.language;
  const Heading = headingLevel;
  const listClass = props.layout === 'list' ? `${styles.days} ${styles.list}` : styles.days;
  return (
    <ol className={listClass}>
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
              {items.map((e) => {
                const site = siteName?.(e.site_id);
                const place = [site, e.location].filter(Boolean).join(' · ');
                return (
                  <li
                    key={e.id}
                    className={e.busy ? `${styles.event} ${styles.busy}` : styles.event}
                  >
                    <p className={styles.time}>
                      {e.all_day
                        ? t('events.allDay')
                        : t('events.timeRange', {
                            start: formatTime(e.starts_at, locale),
                            end: formatTime(e.ends_at, locale),
                          })}
                    </p>
                    <p className={styles.title}>
                      {e.busy ? t('events.busy') : (renderTitle?.(e) ?? e.title)}
                    </p>
                    {place && <p className="muted">{place}</p>}
                    {!e.busy && e.external_guests_allowed && (
                      <p className={styles.badge}>{t('events.externalGuests')}</p>
                    )}
                    {!e.busy && renderExtra?.(e)}
                  </li>
                );
              })}
            </ul>
          )}
        </li>
      ))}
    </ol>
  );
}
