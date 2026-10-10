import { getRouteApi } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { publicCalendarUrl } from '../api/events';
import { CalendarSubscribe } from '../components/CalendarSubscribe';
import {
  PublicCalendar,
  type PublicCalendarProps,
} from '../features/events/calendar/PublicCalendar';
import { PUBLIC_H1, PUBLIC_WRAP } from '../layouts/publicStyles';

const publicRoute = getRouteApi('/_public');

export function EventsPage(props: PublicCalendarProps) {
  const { t } = useTranslation();
  const { settings } = publicRoute.useLoaderData();
  return (
    <div className={`${PUBLIC_WRAP} py-12`} data-ui>
      <div className="atelier-section-heading mb-6">
        <h1 className={PUBLIC_H1}>{t('events.title')}</h1>
        <p className="mt-2 text-md text-tertiary">{t('events.lead')}</p>
      </div>
      <PublicCalendar
        {...props}
        siteName={(id) => settings?.sites.find((site) => site.id === id)?.name}
      />
      <section
        className="mt-10 rounded-xl bg-teal-wash p-5 ring-1 ring-teal-ink/15"
        aria-labelledby="subscribe-title"
      >
        <h2 id="subscribe-title" className="mb-2 font-semibold text-lg text-primary">
          {t('events.subscribeTitle')}
        </h2>
        <p className="mb-3 text-secondary text-sm">{t('events.subscribeLead')}</p>
        <CalendarSubscribe url={publicCalendarUrl()} />
      </section>
    </div>
  );
}
