import { lazy, Suspense, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AppModal } from '../../components/overlay/AppModal';
import { addDays, formatDate, formatDateTime, isoDay } from '../../lib/dates';
import { DEMO_DAY, useDemoEvents } from './demoEvents';
import type { Concept } from './shared';

const Calendar = lazy(() =>
  import('../../features/events/calendar/EventCalendar').then((m) => ({
    default: m.EventCalendar,
  })),
);

/** Isolated sample calendar: real navigation and dialogs, without backend requests or registrations. */
export function DemoAgenda({ concept }: { concept: Concept }) {
  const { t, i18n } = useTranslation();
  const [mounted, setMounted] = useState(false);
  const [from, setFrom] = useState(DEMO_DAY);
  const [selected, setSelected] = useState<string>();
  useEffect(() => setMounted(true), []);
  const events = useDemoEvents(from);
  const event = events.find((e) => e.id === selected);
  const fallback = (
    <ul className="design-agenda-fallback">
      {events.map((event) => (
        <li key={event.id}>
          <button type="button" onClick={() => setSelected(event.id)}>
            <span>{formatDateTime(event.starts_at, i18n.language)}</span>
            <strong>{event.title}</strong>
          </button>
        </li>
      ))}
    </ul>
  );
  return (
    <section
      id="calendar"
      className="design-agenda design-wrap design-section"
      aria-label={t('designs.agendaLabel')}
    >
      <div className="design-agenda-heading">
        <div>
          <p className="design-eyebrow">02 / {t('designs.nav.agenda')}</p>
          <h2>{t(`designs.${concept}.agenda`)}</h2>
        </div>
        <p>{t('designs.agendaLead')}</p>
      </div>
      <p className="design-demo-caption">
        {t('designs.demoWeek', {
          from: formatDate(from, i18n.language),
          to: formatDate(addDays(from, 4), i18n.language),
        })}{' '}
        · {t('designs.allHours')}
      </p>
      {mounted ? (
        <Suspense fallback={fallback}>
          <Calendar
            key={i18n.language}
            initialDate={DEMO_DAY}
            preview
            occurrences={events}
            onOpenEvent={setSelected}
            onRangeChange={(range) => setFrom(isoDay(new Date(range.from)))}
          />
        </Suspense>
      ) : (
        fallback
      )}
      {event && (
        <AppModal
          isOpen
          onOpenChange={(open) => !open && setSelected(undefined)}
          title={event.title}
          description={t('designs.sampleEvent')}
        >
          <p>
            {formatDateTime(event.starts_at, i18n.language)} · {event.location}
          </p>
          <p className="mt-4">{t('designs.eventDetails')}</p>
        </AppModal>
      )}
    </section>
  );
}
