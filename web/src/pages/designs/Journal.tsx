import { useTranslation } from 'react-i18next';
import { BrandShape } from '../../components/brand/BrandShape';
import { type ConceptProps, HeroActions, WorkshopList } from './shared';

export function Journal(props: ConceptProps) {
  const { t } = useTranslation();
  return (
    <>
      <div className="journal-edition design-wrap">
        <span>{t('designs.places')}</span>
        <span>{t('designs.journal.eyebrow')}</span>
      </div>
      <section className="journal-hero design-wrap" aria-labelledby="design-hero-title">
        <div className="journal-copy">
          <p className="design-eyebrow">L'Atelier / Makerspace</p>
          <h1 id="design-hero-title">{t('designs.journal.hero')}</h1>
          <p className="design-lead">{t('designs.journal.lead')}</p>
          <HeroActions {...props} />
        </div>
        <figure className="journal-photo">
          <img
            src="/designs/workshop.webp"
            alt={t('designs.workshopAlt')}
            width={1400}
            height={933}
            fetchPriority="high"
          />
          <span className="journal-photo-index" aria-hidden="true">
            A.
          </span>
          <figcaption>
            <span>{t('designs.journal.caption')}</span>
            <span>{t('designs.samplePhoto')}</span>
          </figcaption>
        </figure>
      </section>
      {props.agenda}
      <aside className="journal-statement design-wrap">
        <BrandShape part="upper" />
        <p>{t('designs.journal.statement')}</p>
        <span className="design-eyebrow">
          L'Atelier
          <br />
          EPITA
        </span>
      </aside>
      <WorkshopList {...props} concept="journal" />
    </>
  );
}
