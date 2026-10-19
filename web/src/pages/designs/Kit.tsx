import { Link } from '@tanstack/react-router';
import { ArrowDown, ArrowUpRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { BrandShape } from '../../components/brand/BrandShape';
import { StoolPlan } from '../../features/site/StoolPlan';
import { EventBoard } from './EventBoard';
import type { KitConcept } from './kitVariants';
import { PoleSections } from './PoleSections';

export function Kit({ concept }: { concept: KitConcept }) {
  const { t } = useTranslation();
  return (
    <>
      <section className="kit-hero design-wrap" aria-labelledby="design-hero-title">
        <div className="kit-copy">
          <p className="design-eyebrow">{t('kit.eyebrow')}</p>
          <h1 id="design-hero-title">{t(`designs.${concept}.hero`)}</h1>
          <p className="design-lead">{t('kit.lead')}</p>
          <div className="kit-hero-actions">
            <Link to="/recruitment" className="design-button">
              {t('kit.join')} <ArrowUpRight aria-hidden="true" />
            </Link>
            <a href="#agenda" className="design-text-link">
              {t('kit.agendaLink')} <ArrowDown aria-hidden="true" />
            </a>
          </div>
        </div>
        <div className="kit-drawing">
          <BrandShape className="kit-drawing-brand" part="upper" />
          <StoolPlan />
          <p className="kit-scroll-caption">
            <span>001 / {t('kit.objectName')}</span>
            <span>{t('kit.scrollHint')} ↓</span>
          </p>
        </div>
      </section>
      <EventBoard concept={concept} />
      <PoleSections />
    </>
  );
}
