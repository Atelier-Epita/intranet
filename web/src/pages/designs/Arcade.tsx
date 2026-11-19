import { ArrowUpRight, Shuffle01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { BrandShape } from '../../components/brand/BrandShape';
import { EventBoard } from './EventBoard';
import { type ConceptProps, POLES } from './shared';

export function Arcade({ onDetail }: ConceptProps) {
  const { t } = useTranslation();
  const [next, setNext] = useState(0);
  return (
    <>
      <section className="arcade-intro design-wrap" aria-labelledby="design-hero-title">
        <div>
          <p className="design-eyebrow">{t('designs.arcade.eyebrow')}</p>
          <h1 id="design-hero-title">{t('designs.arcade.hero')}</h1>
        </div>
        <p className="design-lead">{t('designs.arcade.lead')}</p>
        <BrandShape className="arcade-brand" part="lower" />
      </section>
      <div className="arcade-dashboard design-wrap">
        <EventBoard concept="arcade" />
        <section id="workshops" className="arcade-console" aria-labelledby="arcade-workshops">
          <div className="arcade-console-heading">
            <span aria-hidden="true">+</span>
            <h2 id="arcade-workshops">{t('designs.arcade.poles')}</h2>
          </div>
          <p>{t('designs.arcade.choose')}</p>
          <ol className="arcade-poles">
            {POLES.map((pole, i) => (
              <li key={pole}>
                <button type="button" onClick={() => onDetail(pole)}>
                  <span className="arcade-key">P{i + 1}</span>
                  <strong>{t(`home.poles.${pole}.name`)}</strong>
                  <ArrowUpRight aria-hidden="true" />
                </button>
              </li>
            ))}
          </ol>
          <button
            type="button"
            className="arcade-random"
            onClick={() => {
              onDetail(POLES[next % POLES.length] ?? 'tech');
              setNext(next + 1);
            }}
          >
            <Shuffle01 aria-hidden="true" />
            {t('designs.arcade.surprise')}
          </button>
          <p className="arcade-console-foot">{t('designs.arcade.foot')}</p>
        </section>
      </div>
    </>
  );
}
