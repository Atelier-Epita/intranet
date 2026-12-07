import { Link } from '@tanstack/react-router';
import type { CSSProperties } from 'react';
import { useTranslation } from 'react-i18next';
import { Logo } from '../../components/Logo';
import { PlanetGear, RingGear, SunGear } from './Gear';
import { PoleIllustration } from './PoleIllustration';
import { POLES, SEATS } from './poles';
import './hero-gear.css';

/**
 * Phone and tablet arrival: the whole planetary train, turning. Each planet opens its pole's
 * sheet directly, so a visitor never has to go through the list of poles first.
 */
export function HeroGear() {
  const { t } = useTranslation();
  return (
    <div className="hero-gear">
      <div className="hero-gear-train">
        <RingGear />
        <SunGear />
        <span className="orbit-hub" aria-hidden="true">
          <Logo className="block h-auto w-3/4" />
        </span>
        <span className="orbit-seats">
          {POLES.map((pole, i) => (
            <Link
              key={pole}
              to="/"
              search={{ view: 'poles', pole, from: 'home' } as never}
              className="orbit-node"
              style={{ left: `${SEATS[i]?.[0]}%`, top: `${SEATS[i]?.[1]}%` } as CSSProperties}
            >
              <span className="orbit-bubble">
                <PlanetGear />
                <span className="orbit-label">
                  <span className="pole-icon block w-1/2" aria-hidden="true">
                    <PoleIllustration pole={pole} label="" compact />
                  </span>
                  <span>{t(`home.poles.${pole}.name`)}</span>
                </span>
              </span>
            </Link>
          ))}
        </span>
      </div>
      <p className="hero-gear-hint">{t('site.pickPole')}</p>
    </div>
  );
}
