import { ArrowUpRight } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AppModal } from '../../components/overlay/AppModal';
import { formatDateTime, formatTime } from '../../lib/dates';
import { useDemoEvents } from './demoEvents';
import type { Concept } from './shared';

/** Clickable sample event board near the top of every concept, with a local site filter. */
export function EventBoard({ concept }: { concept: Concept }) {
  const { t, i18n } = useTranslation();
  const [site, setSite] = useState('');
  const [selected, setSelected] = useState<string>();
  const events = useDemoEvents();
  const event = events.find((item) => item.id === selected);
  const visible = events.filter((item) => !site || item.site_id === site);
  return (
    <section id="agenda" className="event-board design-wrap" aria-label={t('designs.agendaLabel')}>
      <div className="event-board-heading">
        <div>
          <p className="design-eyebrow">{t('designs.play.agendaEyebrow')}</p>
          <h2>{t(`designs.${concept}.agenda`)}</h2>
        </div>
        <fieldset className="event-board-filters" aria-label={t('designs.play.filterSite')}>
          {[
            ['', t('designs.play.allSites')],
            ['kb', 'Kremlin-Bicêtre'],
            ['strasbourg', 'Strasbourg'],
          ].map(([id, label]) => (
            <button
              type="button"
              key={id}
              aria-pressed={site === id}
              onClick={() => setSite(id ?? '')}
            >
              {label}
            </button>
          ))}
        </fieldset>
      </div>
      <p className="event-board-note">{t('designs.play.sampleDates')}</p>
      <ul className="event-tickets">
        {visible.map((item) => (
          <li key={item.id}>
            <button type="button" className="event-ticket" onClick={() => setSelected(item.id)}>
              <span className="event-ticket-date">
                <span>
                  {new Intl.DateTimeFormat(i18n.language, {
                    weekday: 'short',
                    timeZone: 'Europe/Paris',
                  }).format(new Date(item.starts_at))}
                </span>
                <strong>
                  {new Intl.DateTimeFormat(i18n.language, {
                    day: '2-digit',
                    timeZone: 'Europe/Paris',
                  }).format(new Date(item.starts_at))}
                </strong>
                <span>{formatTime(item.starts_at, i18n.language)}</span>
              </span>
              <span className="event-ticket-copy">
                <small>{item.location}</small>
                <strong>{item.title}</strong>
                <span>
                  {t('designs.play.eventAction')} <ArrowUpRight aria-hidden="true" />
                </span>
              </span>
            </button>
          </li>
        ))}
      </ul>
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
