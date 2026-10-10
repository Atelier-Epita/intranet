import { getRouteApi, Link } from '@tanstack/react-router';
import {
  Announcement03,
  ArrowRight,
  Calendar,
  CpuChip01,
  Cube01,
  Mail01,
  MarkerPin01,
  Scissors01,
  Tool01,
  Tool02,
} from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import type { PublicEvent } from '../api/types';
import { BrandDecoration } from '../components/brand/BrandDecoration';
import { PublicContactEmail } from '../components/PublicContactEmail';
import { PublicCalendar } from '../features/events/calendar/PublicCalendar';
import { CTA_PRIMARY, PUBLIC_H2, PUBLIC_WRAP } from '../layouts/publicStyles';

const POLES = ['tech', 'bike', 'textile', 'mechanics', 'printing_3d', 'communication'] as const;
const POLE_ICONS = {
  tech: CpuChip01,
  bike: Tool02,
  textile: Scissors01,
  mechanics: Tool01,
  printing_3d: Cube01,
  communication: Announcement03,
};

const publicRoute = getRouteApi('/_public');

export interface HomePageProps {
  today: string;
  days: string[];
  events: PublicEvent[];
  error: boolean;
  nextCursor?: string;
}

/** Public main page (SSR): hero, about, poles, upcoming events and contact. */
export function HomePage({ today, days, events, error, nextCursor }: HomePageProps) {
  const { t } = useTranslation();
  const { settings } = publicRoute.useLoaderData();

  return (
    <div data-ui>
      <section
        className="atelier-hero relative overflow-hidden bg-neutral-950 text-white"
        aria-labelledby="hero-title"
      >
        <div className={`${PUBLIC_WRAP} relative z-10 py-16 sm:py-24`}>
          <h1
            id="hero-title"
            className="max-w-[18ch] font-semibold text-display-md text-white sm:text-display-lg lg:text-display-xl"
          >
            {t('home.heroTitle')}
          </h1>
          <p className="mt-5 max-w-2xl text-lg text-neutral-200 sm:text-xl">{t('home.heroLead')}</p>
          <div className="mt-8 flex flex-wrap gap-3">
            <a className={CTA_PRIMARY} href="#poles">
              <Cube01 className="size-5" aria-hidden="true" />
              {t('home.heroCta')}
            </a>
            <Link
              to="/events"
              className="inline-flex min-h-11 items-center justify-center gap-2 rounded-lg px-5 font-semibold text-md text-white outline-brand-500 outline-offset-2 ring-1 ring-white/40 ring-inset hover:bg-white/10 focus-visible:outline-2"
            >
              <Calendar className="size-5" aria-hidden="true" />
              {t('home.heroEvents')}
            </Link>
          </div>
        </div>
        <BrandDecoration
          placement="right"
          size="lg"
          intensity="accent"
          className="max-sm:left-1/2 max-sm:opacity-25"
        />
      </section>

      <section className={`${PUBLIC_WRAP} pt-16`} aria-labelledby="about-title">
        <h2 id="about-title" className={PUBLIC_H2}>
          {t('home.aboutTitle')}
        </h2>
        <p className="mt-4 max-w-3xl text-lg text-secondary">{t('home.aboutBody')}</p>
      </section>

      <section
        id="poles"
        className={`${PUBLIC_WRAP} scroll-mt-4 pt-16`}
        aria-labelledby="poles-title"
      >
        <h2 id="poles-title" className={PUBLIC_H2}>
          {t('home.polesTitle')}
        </h2>
        <ul className="atelier-poles mt-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {POLES.map((pole) => {
            const Icon = POLE_ICONS[pole];
            return (
              <li
                key={pole}
                className="atelier-pole flex flex-col gap-2 rounded-2xl p-6 shadow-xs ring-1 ring-secondary"
              >
                <span className="mb-3 inline-flex size-10 items-center justify-center rounded-lg bg-primary/70 ring-1 ring-current/10">
                  <Icon className="size-6" aria-hidden="true" />
                </span>
                <h3 className="font-semibold text-lg text-primary">
                  {t(`home.poles.${pole}.name`)}
                </h3>
                <p className="text-md text-tertiary">{t(`home.poles.${pole}.description`)}</p>
              </li>
            );
          })}
        </ul>
      </section>

      <section className={`${PUBLIC_WRAP} pt-16`} aria-labelledby="events-title">
        <div className="atelier-section-heading">
          <h2 id="events-title" className={PUBLIC_H2}>
            {t('home.eventsTitle')}
          </h2>
          <p className="mt-2 mb-6 text-md text-tertiary">{t('home.eventsLead')}</p>
        </div>
        <PublicCalendar
          preview
          events={events}
          days={days}
          today={today}
          error={error}
          nextCursor={nextCursor}
          siteName={(id) => settings?.sites.find((site) => site.id === id)?.name}
        />
        <p className="mt-6">
          <Link
            to="/events"
            className="inline-flex items-center gap-1 font-semibold text-brand-secondary underline-offset-4 outline-focus-ring hover:underline focus-visible:outline-2"
          >
            {t('home.seeMoreEvents')} <ArrowRight className="size-4" aria-hidden="true" />
          </Link>
        </p>
      </section>

      <section
        id="contact"
        className={`${PUBLIC_WRAP} scroll-mt-4 pt-16`}
        aria-labelledby="contact-title"
      >
        <h2 id="contact-title" className={PUBLIC_H2}>
          {t('home.contactTitle')}
        </h2>
        <div className="mt-6 grid gap-6 md:grid-cols-2">
          <div className="flex flex-col gap-4 rounded-2xl bg-teal-wash p-6 ring-1 ring-teal-ink/15">
            <p className="text-md text-secondary">{t('home.contactBody')}</p>
            {settings?.contact_email_image && (
              <p className="flex flex-wrap items-center gap-2 text-md">
                <Mail01 className="size-5 text-fg-quaternary" aria-hidden="true" />
                <span className="font-semibold text-primary">{t('home.contactEmail')}</span>
                <PublicContactEmail settings={settings} />
              </p>
            )}
          </div>
          {settings && settings.sites.length > 0 && (
            <div className="flex flex-col gap-4">
              <h3 className="font-semibold text-lg text-primary">{t('home.sitesTitle')}</h3>
              <ul className="grid gap-3">
                {settings.sites.map((site) => (
                  <li key={site.id} className="flex gap-3 rounded-xl p-4 ring-1 ring-secondary">
                    <MarkerPin01
                      className="mt-0.5 size-5 shrink-0 text-fg-brand-primary"
                      aria-hidden="true"
                    />
                    <div>
                      <p className="font-semibold text-primary">{site.name}</p>
                      <address className="text-tertiary not-italic">{site.address}</address>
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
