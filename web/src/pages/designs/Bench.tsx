import { useTranslation } from 'react-i18next';
import { PrinterDrawing } from './PrinterDrawing';
import { type ConceptProps, HeroActions, WorkshopList } from './shared';

export function Bench(props: ConceptProps) {
  const { t } = useTranslation();
  return (
    <>
      <section className="bench-hero" aria-labelledby="design-hero-title">
        <div className="design-wrap bench-hero-grid">
          <div className="bench-copy">
            <p className="design-eyebrow">
              <span className="bench-square" /> {t('designs.bench.eyebrow')}
            </p>
            <h1 id="design-hero-title">{t('designs.bench.hero')}</h1>
            <p className="design-lead">{t('designs.bench.lead')}</p>
            <HeroActions {...props} />
            <p className="bench-coordinate">FR / {t('designs.places')}</p>
          </div>
          <figure>
            <div className="bench-diagram-title">
              <span>L'ATELIER / FAB. 01</span>
              <span>ISO · 120°</span>
            </div>
            <PrinterDrawing />
            <figcaption>{t('designs.bench.drawingNote')}</figcaption>
          </figure>
        </div>
      </section>
      {props.agenda}
      <ol className="bench-process design-wrap">
        {t('designs.steps', { returnObjects: true }).map((step, i) => (
          <li key={step.title}>
            <span>0{i + 1}</span>
            <div>
              <h2>{step.title}</h2>
              <p>{step.body}</p>
            </div>
          </li>
        ))}
      </ol>
      <WorkshopList {...props} concept="bench" />
    </>
  );
}
