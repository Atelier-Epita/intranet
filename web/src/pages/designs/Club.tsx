import { ArrowDown, ArrowUpRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { BrandShape } from '../../components/brand/BrandShape';
import { Logo } from '../../components/Logo';
import { EventBoard } from './EventBoard';
import { type ConceptProps, WorkshopList } from './shared';

/** A student workshop noticeboard, with bold lettering and events immediately below the masthead. */
export function Club(props: ConceptProps) {
  const { t } = useTranslation();
  return (
    <>
      <section className="club-hero design-wrap" aria-labelledby="design-hero-title">
        <BrandShape className="club-lines" part="upper" />
        <div className="club-copy">
          <p className="design-eyebrow">{t('designs.club.eyebrow')}</p>
          <h1 id="design-hero-title">{t('designs.club.hero')}</h1>
          <p className="design-lead">{t('designs.club.lead')}</p>
          <a href="#agenda" className="club-agenda-link">
            {t('designs.play.seeEvents')} <ArrowDown aria-hidden="true" />
          </a>
        </div>
        <div className="club-sticker-stack">
          <span className="club-round-sticker">{t('designs.club.sticker')}</span>
          <div className="club-logo-sticker">
            <Logo />
            <span>{t('designs.places')}</span>
          </div>
          <button
            type="button"
            className="club-visit-sticker"
            onClick={() => props.onDetail('visit')}
          >
            {t('designs.club.visit')} <ArrowUpRight aria-hidden="true" />
          </button>
        </div>
      </section>
      <EventBoard concept="club" />
      <WorkshopList {...props} concept="club" />
    </>
  );
}
