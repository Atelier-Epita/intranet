import { getRouteApi, Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import type { PublicEvent } from '../api/types';
import { EventList } from '../components/EventList';
import styles from './HomePage.module.css';

const POLES = ['tech', 'velo', 'textile', 'mecanique', 'impression3d', 'communication'] as const;

const publicRoute = getRouteApi('/_public');

export interface HomePageProps {
  today: string;
  days: string[];
  events: PublicEvent[];
  error: boolean;
}

export function HomePage({ today, days, events, error }: HomePageProps) {
  const { t } = useTranslation();
  const { settings } = publicRoute.useLoaderData();

  return (
    <>
      <section className={styles.hero} aria-labelledby="hero-title">
        <div className={`container ${styles.heroInner}`}>
          <h1 id="hero-title" className={styles.heroTitle}>
            {t('home.heroTitle')}
          </h1>
          <p className={styles.lead}>{t('home.heroLead')}</p>
          <p className={styles.actions}>
            <a className="button button-primary" href="#poles">
              {t('home.heroCta')}
            </a>
            <Link className="button" to="/evenements">
              {t('home.heroEvents')}
            </Link>
          </p>
        </div>
        <div className={styles.shape} aria-hidden="true" />
      </section>

      <section className={`container ${styles.section}`} aria-labelledby="about-title">
        <h2 id="about-title">{t('home.aboutTitle')}</h2>
        <p className={styles.prose}>{t('home.aboutBody')}</p>
      </section>

      <section id="poles" className={`container ${styles.section}`} aria-labelledby="poles-title">
        <h2 id="poles-title">{t('home.polesTitle')}</h2>
        <ul className={styles.poles}>
          {POLES.map((pole) => (
            <li key={pole} className={styles.pole}>
              <h3>{t(`home.poles.${pole}.name`)}</h3>
              <p>{t(`home.poles.${pole}.description`)}</p>
            </li>
          ))}
        </ul>
      </section>

      <section className={`container ${styles.section}`} aria-labelledby="events-title">
        <h2 id="events-title">{t('home.eventsTitle')}</h2>
        <p className="muted">{t('home.eventsLead')}</p>
        {error ? (
          <p className="alert">{t('events.loadError')}</p>
        ) : (
          <EventList
            events={events}
            days={days}
            today={today}
            siteName={(id) => settings?.sites.find((site) => site.id === id)?.name}
          />
        )}
        <p className={styles.more}>
          <Link to="/evenements">
            {t('home.seeMoreEvents')} <span aria-hidden="true">→</span>
          </Link>
        </p>
      </section>

      <section
        id="contact"
        className={`container ${styles.section}`}
        aria-labelledby="contact-title"
      >
        <h2 id="contact-title">{t('home.contactTitle')}</h2>
        <div className={styles.contact}>
          <div>
            <p className={styles.prose}>{t('home.contactBody')}</p>
            {settings?.contact_email && (
              <p>
                <strong>{t('home.contactEmail')}</strong>{' '}
                <a href={`mailto:${settings.contact_email}`}>{settings.contact_email}</a>
              </p>
            )}
          </div>
          {settings && settings.sites.length > 0 && (
            <div>
              <h3>{t('home.sitesTitle')}</h3>
              <ul className={styles.sites}>
                {settings.sites.map((site) => (
                  <li key={site.id}>
                    <strong>{site.name}</strong>
                    <address>{site.address}</address>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>
      </section>
    </>
  );
}
