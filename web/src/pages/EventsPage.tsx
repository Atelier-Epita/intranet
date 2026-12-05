import { getRouteApi } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { publicCalendarUrl } from '../api/events';
import { CalendarSubscribe } from '../components/CalendarSubscribe';
import {
  PublicCalendar,
  type PublicCalendarProps,
} from '../features/events/calendar/PublicCalendar';
import { NextEvent } from '../features/site/NextEvent';
import { EYEBROW, LEAD, PUBLIC_H1, PUBLIC_WRAP } from '../layouts/publicStyles';

const publicRoute = getRouteApi('/_public');

export function EventsPage(props: PublicCalendarProps & { now?: string }) {
  const { t } = useTranslation();
  const { settings } = publicRoute.useLoaderData();
  return (
    <div className={`${PUBLIC_WRAP} py-8 lg:py-12`} data-ui>
      <div className="mb-8">
        <p className={`${EYEBROW} paper-mark text-ink-muted`}>{t('site.eventsEyebrow')}</p>
        <h1 className={`${PUBLIC_H1} my-5`}>{t('events.title')}</h1>
        <p className={LEAD}>{t('events.lead')}</p>
        {props.now && (
          <div className="mt-4">
            <NextEvent events={props.events} sites={settings?.sites ?? []} now={props.now} />
          </div>
        )}
      </div>
      <PublicCalendar
        {...props}
        siteName={(id) => settings?.sites.find((site) => site.id === id)?.name}
      />
      <section className="mt-10 border-paper-line border-t pt-8" aria-labelledby="subscribe-title">
        <p className={EYEBROW}>{t('site.subscribeEyebrow')}</p>
        <h2 id="subscribe-title" className="mt-3 mb-2 font-bold text-2xl text-ink">
          {t('events.subscribeTitle')}
        </h2>
        <p className="mb-4 max-w-[60ch] text-ink-muted text-sm">{t('events.subscribeLead')}</p>
        <CalendarSubscribe url={publicCalendarUrl()} />
      </section>
    </div>
  );
}
