import { getRouteApi, Link, useNavigate, useRouterState } from '@tanstack/react-router';
import { ArrowUpRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import type { PublicEvent } from '../api/types';
import { HeroGear } from '../features/site/HeroGear';
import { NextEvent } from '../features/site/NextEvent';
import { PoleOrbit } from '../features/site/PoleOrbit';
import { POLES, type Pole } from '../features/site/poles';
import { CTA_PRIMARY, EYEBROW, LEAD, PUBLIC_H1, PUBLIC_WRAP } from '../layouts/publicStyles';

const publicRoute = getRouteApi('/_public');

export interface HomePageProps {
  now: string;
  events: PublicEvent[];
}

/**
 * Public main page (SSR), ordered by the visitor journey: who we are, what is on, joining, then
 * the poles. Fits one screen on wide, tall enough viewports.
 */
export function HomePage({ now, events }: HomePageProps) {
  const { t } = useTranslation();
  const { settings } = publicRoute.useLoaderData();
  const navigate = useNavigate();
  const search = useRouterState({ select: (s) => s.location.search }) as Record<string, unknown>;
  // Below the desktop layout the poles are their own screen; wide screens show everything.
  const onPoles = search.view === 'poles';
  const pole = POLES.find((name) => name === search.pole) ?? null;
  const notOnPoles = onPoles ? 'max-lg:hidden' : '';

  function select(next: Pole | null) {
    const params = new URLSearchParams();
    if (onPoles) params.set('view', 'poles');
    if (next) params.set('pole', next);
    const query = params.toString();
    void navigate({ href: query ? `/?${query}` : '/', replace: true, resetScroll: false });
  }

  return (
    <div className={`${PUBLIC_WRAP} home flex flex-col gap-4 py-4`} data-ui>
      {onPoles && <h1 className="font-bold text-2xl text-ink lg:hidden">{t('site.nav.poles')}</h1>}

      <div className="home-intro flex flex-col gap-4 lg:grid lg:grid-cols-[0.75fr_1.25fr] lg:items-center lg:gap-8">
        <section aria-labelledby="hero-title" className={notOnPoles}>
          <div>
            <p className={`${EYEBROW} text-ink-muted`}>{t('site.eyebrow')}</p>
            <h1 id="hero-title" className={`${PUBLIC_H1} my-3`}>
              {t('site.hero')}
            </h1>
            <HeroGear />
            <p className={LEAD}>{t('site.lead')}</p>
            <p className="home-invite mt-2 max-w-[52ch] text-ink-muted text-sm">
              {t('site.recruitmentLead')}
            </p>
          </div>
          <div className="mt-3">
            <NextEvent events={events} sites={settings?.sites ?? []} now={now} toAgenda />
          </div>
          <Link to="/recruitment" className={`${CTA_PRIMARY} mt-3 max-lg:w-full max-lg:max-w-md`}>
            {t('site.join')} <ArrowUpRight aria-hidden="true" />
          </Link>
        </section>
        <div className={`home-stage min-w-0 ${onPoles ? '' : 'max-lg:hidden'}`}>
          <PoleOrbit selected={pole} onSelect={select} />
        </div>
      </div>
    </div>
  );
}
