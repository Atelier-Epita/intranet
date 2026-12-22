import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { Logo } from '../../components/Logo';
import { RingGear, SunGear } from './Gear';
import { PoleBubble } from './PoleBubble';
import { POLES, seatStyle } from './poles';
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
              style={seatStyle(i)}
            >
              <PoleBubble pole={pole} />
            </Link>
          ))}
        </span>
      </div>
      <p className="hero-gear-hint">{t('site.pickPole')}</p>
    </div>
  );
}
