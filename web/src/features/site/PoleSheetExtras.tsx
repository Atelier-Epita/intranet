import { Link } from '@tanstack/react-router';
import { ArrowUpRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { CTA_PRIMARY } from '../../layouts/publicStyles';
import { PlanetGear } from './Gear';
import { PoleIllustration } from './PoleIllustration';
import { POLES, type Pole } from './poles';
import './pole-extras.css';

/** Phone and tablet part of the sheet: what one can do in the pole, and how to join it. */
export function PoleActions({ pole }: { pole: Pole }) {
  const { t } = useTranslation();
  const actions = t(`site.can.${pole}`, { returnObjects: true }) as string[];
  return (
    <div className="sheet-actions lg:hidden">
      <h3 className="font-bold text-ink text-sm">{t('site.canTitle')}</h3>
      <ul>
        {actions.map((action) => (
          <li key={action}>{action}</li>
        ))}
      </ul>
      <Link to="/recruitment" className={`${CTA_PRIMARY} w-full`}>
        {t('site.joinPole')} <ArrowUpRight aria-hidden="true" />
      </Link>
    </div>
  );
}

/** Six small gears to jump from one pole to another with a single tap. */
export function PoleSwitcher({ pole, onSelect }: { pole: Pole; onSelect: (pole: Pole) => void }) {
  const { t } = useTranslation();
  return (
    <fieldset className="pole-switcher lg:hidden">
      <legend className="sr-only">{t('site.switchPole')}</legend>
      {POLES.map((name) => (
        <button
          key={name}
          type="button"
          aria-pressed={name === pole}
          aria-label={t('site.showPole', { name: t(`home.poles.${name}.name`) })}
          onClick={() => onSelect(name)}
        >
          <PlanetGear />
          <span aria-hidden="true">
            <PoleIllustration pole={name} label="" compact />
          </span>
        </button>
      ))}
    </fieldset>
  );
}
