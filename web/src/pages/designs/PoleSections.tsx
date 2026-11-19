import { Link } from '@tanstack/react-router';
import { ArrowUpRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { PoleIllustration } from '../../features/site/PoleIllustration';
import { POLES, type Pole } from './shared';

/** Set a local or S3 image URL per pole to replace its illustrated placeholder. */
const POLE_IMAGES: Partial<Record<Pole, string>> = {};

export function PoleSections() {
  const { t } = useTranslation();
  return (
    <section id="workshops" className="kit-poles design-wrap">
      <div className="kit-poles-heading">
        <p className="design-eyebrow">{t('kit.polesEyebrow')}</p>
        <h2>{t('kit.polesTitle')}</h2>
      </div>
      {POLES.map((pole, i) => (
        <section
          key={pole}
          id={`pole-${pole}`}
          className="kit-pole-section"
          aria-labelledby={`pole-title-${pole}`}
        >
          <figure className="kit-pole-image">
            {POLE_IMAGES[pole] ? (
              <img
                src={POLE_IMAGES[pole]}
                alt={t(`home.poles.${pole}.name`)}
                loading="lazy"
                width={560}
                height={420}
              />
            ) : (
              <PoleIllustration
                pole={pole}
                label={`${t('kit.imagePlaceholder')} : ${t(`home.poles.${pole}.name`)}`}
              />
            )}
            <figcaption>
              <span>0{i + 1}</span>
              {t('kit.imagePlaceholder')}
            </figcaption>
          </figure>
          <div className="kit-pole-copy">
            <p className="design-eyebrow">{t('kit.poleNumber', { number: `0${i + 1}` })}</p>
            <h3 id={`pole-title-${pole}`}>{t(`home.poles.${pole}.name`)}</h3>
            <p>{t(`kit.poles.${pole}`)}</p>
            <Link to="/recruitment">
              {t('kit.joinPole')} <ArrowUpRight aria-hidden="true" />
            </Link>
          </div>
        </section>
      ))}
    </section>
  );
}
