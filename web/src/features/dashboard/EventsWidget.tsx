import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Calendar } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listOccurrences } from '../../api/events';
import { useAdminMode } from '../../app/useAdminMode';
import { addDays, formatDay, formatTime, isoDay, startOfDayIso } from '../../lib/dates';
import { eventKeys } from '../events/queries';
import { rowLink, Widget, WidgetList, WidgetRow } from './Widget';

const DAYS = 5;

/** Next occurrences over 5 days; busy ("Réservé") slots are greyed out. */
export function EventsWidget() {
  const { t, i18n } = useTranslation();
  const [adminMode] = useAdminMode();
  const today = isoDay(new Date());
  const range = { from: startOfDayIso(today), to: startOfDayIso(addDays(today, DAYS)) };
  const query = useQuery({
    queryKey: [...eventKeys.occurrences(), 'dashboard', range, adminMode],
    queryFn: ({ signal }) => listOccurrences({ ...range, limit: 8 }, signal),
  });
  return (
    <Widget
      title={t('dashboard.events.title')}
      description={t('dashboard.events.lead')}
      icon={Calendar}
      more={{ to: '/app/events' }}
      query={query}
      empty={t('dashboard.events.empty')}
      isEmpty={(page) => page.items.length === 0}
    >
      {(page) => (
        <WidgetList>
          {page.items.map((o) => {
            const day = formatDay(isoDay(new Date(o.starts_at)), i18n.language);
            const when = o.all_day
              ? `${day} · ${t('dashboard.events.allDay')}`
              : `${day} · ${formatTime(o.starts_at, i18n.language)}`;
            return (
              <WidgetRow
                key={o.id}
                muted={o.busy}
                title={
                  o.busy ? (
                    t('ui.calendar.busy')
                  ) : (
                    <Link
                      to="/app/events"
                      search={{
                        modal: 'event',
                        id: o.event_id,
                        at: o.recurring ? o.starts_at : undefined,
                      }}
                      className={rowLink}
                    >
                      {o.title}
                    </Link>
                  )
                }
                meta={o.location ? `${when} · ${o.location}` : when}
              />
            );
          })}
        </WidgetList>
      )}
    </Widget>
  );
}
