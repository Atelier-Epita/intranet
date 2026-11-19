import { ArrowUpRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { BrandShape } from '../../components/brand/BrandShape';
import { type ConceptProps, HeroActions, WorkshopList } from './shared';

export function House(props: ConceptProps) {
  const { t } = useTranslation();
  return (
    <>
      <section className="house-hero design-wrap" aria-labelledby="design-hero-title">
        <div className="house-collage">
          <figure className="house-main-photo">
            <img
              src="/designs/workbench.webp"
              alt={t('designs.workbenchAlt')}
              width={1000}
              height={667}
              fetchPriority="high"
            />
            <figcaption>{t('designs.samplePhoto')}</figcaption>
          </figure>
          <div className="house-note">
            <span aria-hidden="true">↳</span>
            <p>{t('designs.house.note')}</p>
          </div>
          <BrandShape className="house-linework" part="upper" />
        </div>
        <div className="house-copy">
          <p className="design-eyebrow">{t('designs.house.eyebrow')}</p>
          <h1 id="design-hero-title">{t('designs.house.hero')}</h1>
          <p className="design-lead">{t('designs.house.lead')}</p>
          <HeroActions {...props} />
          <p className="house-places">{t('designs.places')}</p>
        </div>
      </section>
      {props.agenda}
      <WorkshopList {...props} concept="house" />
      <aside className="house-invitation design-wrap">
        <span aria-hidden="true" className="house-asterisk">
          ✳
        </span>
        <div>
          <h2>{t('designs.house.invitation')}</h2>
          <p>{t('designs.house.invitationBody')}</p>
        </div>
        <button type="button" className="design-text-link" onClick={() => props.onDetail('visit')}>
          {t('designs.firstVisit')} <ArrowUpRight aria-hidden="true" />
        </button>
      </aside>
    </>
  );
}
