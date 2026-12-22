import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { formatDay, formatTime, isoDay } from '../lib/dates';
import { StatusBadge } from './StatusBadge';
import { cx } from './ui/utils/cx';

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
  return (
    <ol
      className={cx(
        'grid gap-4',
        props.layout === 'list' ? 'grid-cols-1' : 'grid-cols-[repeat(auto-fill,minmax(13rem,1fr))]',
      )}
      data-ui
    >
      {[...groupByDay(events, days)].map(([day, items]) => (
        <li key={day} className="min-w-0 border-brand-500 border-t-4 pt-3">
          <Heading className="mb-2 flex flex-wrap items-baseline gap-2 font-semibold text-md text-primary capitalize">
            {formatDay(day, locale)}
            {day === today && (
              <span className="rounded-full bg-brand-solid px-2 font-medium text-black text-xs normal-case">
                {t('events.today')}
              </span>
            )}
          </Heading>
          {items.length === 0 ? (
            <p className="text-sm text-tertiary">{t('events.noEventDay')}</p>
          ) : (
            <ul className="flex flex-col gap-3">
              {items.map((e) => {
                const site = siteName?.(e.site_id);
                const place = [site, e.location].filter(Boolean).join(' · ');
                return (
                  <li
                    key={e.id}
                    className={cx(
                      'relative min-w-0 border-l-2 pl-3 text-sm',
                      e.busy ? 'border-secondary border-dashed text-tertiary' : 'border-brand-500',
                    )}
                  >
                    <p className="text-tertiary">
                      {e.all_day
                        ? t('events.allDay')
                        : t('events.timeRange', {
                            start: formatTime(e.starts_at, locale),
                            end: formatTime(e.ends_at, locale),
                          })}
                    </p>
                    <p
                      className={cx(
                        'break-words',
                        e.busy ? 'italic' : 'font-semibold text-md text-primary',
                      )}
                    >
                      {e.busy ? t('events.busy') : (renderTitle?.(e) ?? e.title)}
                    </p>
                    {place && <p className="break-words text-tertiary">{place}</p>}
                    {!e.busy && e.external_guests_allowed && (
                      <p className="mt-1">
                        <StatusBadge tone="success" dot={false}>
                          {t('events.externalGuests')}
                        </StatusBadge>
                      </p>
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
