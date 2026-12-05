import { Link } from '@tanstack/react-router';
import type { CSSProperties } from 'react';
import { useTranslation } from 'react-i18next';
import { Logo } from '../../components/Logo';
import { PlanetGear, RingGear, SunGear } from './Gear';
import { PoleIllustration } from './PoleIllustration';
import { POLES, SEATS } from './poles';
import './hero-gear.css';

/**
 * Phone and tablet arrival: the whole planetary train, turning. It is one large link to the
 * Pôles screen, so there are no small moving targets to aim at.
 */
export function HeroGear() {
  const { t } = useTranslation();
  return (
    <div className="hero-gear">
      <Link to="/" search={{ view: 'poles' } as never} className="hero-gear-link">
        <span className="hero-gear-train" aria-hidden="true">
          <RingGear />
          <SunGear />
          <span className="orbit-hub">
            <Logo className="block h-auto w-3/4" />
          </span>
          <span className="orbit-seats">
            {POLES.map((pole, i) => (
              <span
                key={pole}
                className="orbit-node"
                style={{ left: `${SEATS[i]?.[0]}%`, top: `${SEATS[i]?.[1]}%` } as CSSProperties}
              >
                <span className="orbit-bubble">
                  <PlanetGear />
                  <span className="orbit-label">
                    <span className="pole-icon block w-1/2">
                      <PoleIllustration pole={pole} label="" compact />
                    </span>
                    <span>{t(`home.poles.${pole}.name`)}</span>
                  </span>
                </span>
              </span>
            ))}
          </span>
        </span>
        <span className="hero-gear-hint">{t('site.explorePoles')}</span>
      </Link>
    </div>
  );
}
