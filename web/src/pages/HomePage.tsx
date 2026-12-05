import { getRouteApi, Link, useNavigate, useRouterState } from '@tanstack/react-router';
import { ArrowUpRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import type { PublicEvent } from '../api/types';
import { EventTimeline } from '../features/site/EventTimeline';
import { NextEvent } from '../features/site/NextEvent';
import { PoleOrbit } from '../features/site/PoleOrbit';
import { POLES, type Pole } from '../features/site/poles';
import { CTA_PRIMARY, EYEBROW, LEAD, PUBLIC_H1, PUBLIC_WRAP } from '../layouts/publicStyles';

const publicRoute = getRouteApi('/_public');

/** Views of the phone layout; wide screens show them all at once. */
const VIEWS = ['discover', 'poles', 'agenda'] as const;
type View = (typeof VIEWS)[number];

export interface HomePageProps {
  now: string;
  days: string[];
  events: PublicEvent[];
  error: boolean;
}

/**
 * Public main page (SSR), ordered by the visitor journey: who we are and joining, the poles,
 * then the next sessions. Fits one screen on wide, tall enough viewports.
 */
export function HomePage({ now, days, events, error }: HomePageProps) {
  const { t } = useTranslation();
  const { settings } = publicRoute.useLoaderData();
  const navigate = useNavigate();
  const search = useRouterState({ select: (s) => s.location.search }) as Record<string, unknown>;
  const view: View = VIEWS.find((name) => name === search.view) ?? 'discover';
  const pole = POLES.find((name) => name === search.pole) ?? null;
  const only = (name: View) => (view === name ? '' : 'max-lg:hidden');

  function update(next: { view: View; pole: Pole | null }) {
    const params = new URLSearchParams();
    if (next.view !== 'discover') params.set('view', next.view);
    if (next.pole) params.set('pole', next.pole);
    const query = params.toString();
    void navigate({ href: query ? `/?${query}` : '/', replace: true, resetScroll: false });
  }

  const show = (next: View) => update({ view: next, pole });

  return (
    <div className={`${PUBLIC_WRAP} home flex flex-col gap-4 py-4`} data-ui>
      <fieldset className="m-0 grid min-w-0 grid-cols-3 gap-1 border-0 p-0 lg:hidden">
        <legend className="sr-only">{t('site.viewsLabel')}</legend>
        {VIEWS.map((name) => (
          <button
            key={name}
            type="button"
            aria-pressed={view === name}
            onClick={() => show(name)}
            className="min-h-11 cursor-pointer border-paper-line border-b-2 font-bold text-ink text-sm outline-focus-ring hover:bg-paper-soft focus-visible:outline-2 aria-pressed:border-brand-500"
          >
            {t(`site.views.${name}`)}
          </button>
        ))}
      </fieldset>

      <div
        className={`home-intro flex gap-4 ${view === 'poles' ? 'flex-col-reverse' : 'flex-col'} ${view === 'agenda' ? 'max-lg:order-last' : ''} lg:grid lg:grid-cols-[0.75fr_1.25fr] lg:items-center lg:gap-8`}
      >
        <section aria-labelledby="hero-title">
          <div className={only('discover')}>
            <p className={`${EYEBROW} text-ink-muted`}>{t('site.eyebrow')}</p>
            <h1 id="hero-title" className={`${PUBLIC_H1} my-3`}>
              {t('site.hero')}
            </h1>
            <p className={LEAD}>{t('site.lead')}</p>
            <p className="home-invite mt-2 max-w-[52ch] text-ink-muted text-sm">
              {t('site.recruitmentLead')}
            </p>
          </div>
          <div className={`mt-3 ${only('discover')}`}>
            <NextEvent events={events} sites={settings?.sites ?? []} now={now} />
          </div>
          <Link to="/recruitment" className={`${CTA_PRIMARY} mt-3 max-lg:w-full`}>
            {t('site.join')} <ArrowUpRight aria-hidden="true" />
          </Link>
        </section>
        <div className={`home-stage min-w-0 ${only('poles')}`}>
          <PoleOrbit selected={pole} onSelect={(next) => update({ view, pole: next })} />
        </div>
      </div>

      <div className={only('agenda')}>
        <EventTimeline days={days} events={events} sites={settings?.sites ?? []} error={error} />
      </div>
    </div>
  );
}
