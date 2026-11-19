import { getRouteApi, Link } from '@tanstack/react-router';
import {
  ArrowDown,
  ArrowUpRight,
  Calendar,
  ChevronDown,
  Mail01,
  MarkerPin01,
} from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { PublicEvent } from '../api/types';
import { PublicContactEmail } from '../components/PublicContactEmail';
import { PublicCalendar } from '../features/events/calendar/PublicCalendar';
import { EventTickets } from '../features/site/EventTickets';
import { PoleSections } from '../features/site/PoleSections';
import { StoolPlan } from '../features/site/StoolPlan';
import {
  CTA_PRIMARY,
  EYEBROW,
  LEAD,
  PUBLIC_H1,
  PUBLIC_H2,
  PUBLIC_WRAP,
  TEXT_LINK,
} from '../layouts/publicStyles';

const publicRoute = getRouteApi('/_public');

export interface HomePageProps {
  today: string;
  days: string[];
  events: PublicEvent[];
  error: boolean;
  nextCursor?: string;
}

/** Public main page (SSR): assembly hero, upcoming events, poles, recruitment and contact. */
export function HomePage({ today, days, events, error, nextCursor }: HomePageProps) {
  const { t } = useTranslation();
  const { settings } = publicRoute.useLoaderData();
  const sites = settings?.sites ?? [];
  const siteName = (id: string) => sites.find((site) => site.id === id)?.name;

  return (
    <div data-ui>
      <section
        className={`${PUBLIC_WRAP} relative overflow-hidden py-7 md:grid md:grid-cols-[0.9fr_1.1fr] md:items-center md:gap-8 md:overflow-visible md:pt-8 md:pb-6`}
        aria-labelledby="hero-title"
      >
        <div className="relative z-10">
          <p className={`${EYEBROW} paper-mark max-w-[36ch] text-ink-muted`}>{t('site.eyebrow')}</p>
          <h1 id="hero-title" className={`${PUBLIC_H1} my-5`}>
            {t('site.hero')}
          </h1>
          <p className={LEAD}>{t('site.lead')}</p>
          <div className="mt-6 flex flex-col items-start gap-4 sm:flex-row sm:flex-wrap sm:items-center sm:gap-5">
            <Link to="/recruitment" className={CTA_PRIMARY}>
              {t('site.join')} <ArrowUpRight aria-hidden="true" />
            </Link>
            <a href="#agenda" className={TEXT_LINK}>
              {t('site.agendaLink')} <ArrowDown aria-hidden="true" />
            </a>
          </div>
        </div>
        <div className="pointer-events-none absolute top-3 -right-28 w-full opacity-10 md:pointer-events-auto md:relative md:top-auto md:right-auto md:min-w-0 md:opacity-100">
          <StoolPlan />
          <p className="flex flex-col gap-1 border-paper-line border-t pt-3 font-mono text-ink-muted text-xs max-md:hidden lg:flex-row lg:items-center lg:justify-between lg:gap-4">
            <span>001 / {t('site.objectName')}</span>
            <span>{t('site.scrollHint')} ↓</span>
          </p>
        </div>
      </section>

      <EventTickets events={events} sites={sites} error={error} />

      <PoleSections />

      <FullCalendar
        today={today}
        days={days}
        events={events}
        error={error}
        nextCursor={nextCursor}
        siteName={siteName}
      />

      <section className={PUBLIC_WRAP} aria-labelledby="join-title">
        <div className="flex flex-col items-start justify-between gap-6 border-paper-line border-y py-8 md:flex-row md:items-center md:gap-12 md:py-12">
          <div>
            <p className={EYEBROW}>{t('site.recruitmentEyebrow')}</p>
            <h2 id="join-title" className={`${PUBLIC_H2} mt-4 max-w-[22ch] sm:text-[2.5rem]`}>
              {t('site.recruitmentTitle')}
            </h2>
            <p className="mt-4 max-w-[52ch] text-ink-muted">{t('site.recruitmentLead')}</p>
          </div>
          <Link to="/recruitment" className={`${CTA_PRIMARY} shrink-0`}>
            {t('site.join')} <ArrowUpRight aria-hidden="true" />
          </Link>
        </div>
      </section>

      <section
        id="contact"
        className={`${PUBLIC_WRAP} scroll-mt-4 pt-12`}
        aria-labelledby="contact-title"
      >
        <p className={EYEBROW}>{t('site.contactEyebrow')}</p>
        <h2 id="contact-title" className={`${PUBLIC_H2} mt-4`}>
          {t('home.contactTitle')}
        </h2>
        <div className="mt-6 grid gap-6 md:grid-cols-2 md:gap-12">
          <div className="flex flex-col gap-4 border-paper-line border-l pl-4 sm:pl-6">
            <p className="max-w-[48ch] text-ink-muted text-md">{t('home.contactBody')}</p>
            {settings?.contact_email_image && (
              <p className="flex flex-wrap items-center gap-2 text-md">
                <Mail01 className="size-5 text-ink-muted" aria-hidden="true" />
                <span className="font-bold text-ink">{t('home.contactEmail')}</span>
                <PublicContactEmail settings={settings} />
              </p>
            )}
          </div>
          {sites.length > 0 && (
            <div>
              <h3 className="font-bold text-ink text-lg">{t('home.sitesTitle')}</h3>
              <ul className="mt-3 grid gap-3">
                {sites.map((site) => (
                  <li key={site.id} className="flex gap-3 border border-paper-line bg-paper p-4">
                    <MarkerPin01 className="mt-0.5 size-5 shrink-0 text-ink" aria-hidden="true" />
                    <div>
                      <p className="font-bold text-ink">{site.name}</p>
                      <address className="text-ink-muted not-italic">{site.address}</address>
                    </div>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>
      </section>
    </div>
  );
}

/** Full-day calendar in a native disclosure; mounted only once opened. */
function FullCalendar(props: HomePageProps & { siteName: (id: string) => string | undefined }) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  return (
    <details
      className={`${PUBLIC_WRAP} group mt-8 mb-12`}
      onToggle={(event) => setOpen(event.currentTarget.open)}
    >
      <summary className="flex cursor-pointer list-none items-center gap-3 border-paper-line border-y py-5 font-bold text-ink outline-focus-ring focus-visible:outline-2 group-open:border-b-0">
        <Calendar className="size-5" aria-hidden="true" />
        <span>{t('site.fullCalendar')}</span>
        <ChevronDown
          className="ml-auto size-5 transition-transform group-open:rotate-180 motion-reduce:transition-none"
          aria-hidden="true"
        />
      </summary>
      {open && (
        <div className="border-paper-line border-b pt-2 pb-6">
          <PublicCalendar preview {...props} />
        </div>
      )}
    </details>
  );
}
