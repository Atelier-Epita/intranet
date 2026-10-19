import { Link } from '@tanstack/react-router';
import { ArrowUpRight } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { AppModal } from '../../components/overlay/AppModal';
import { LanguageSwitcher, ThemeToggle } from '../../components/PrefsControls';
import { Arcade } from './Arcade';
import { Bench } from './Bench';
import { CalendarDisclosure } from './CalendarDisclosure';
import { Club } from './Club';
import { EventBoard } from './EventBoard';
import { House } from './House';
import { Journal } from './Journal';
import { Kit } from './Kit';
import { KitTexture } from './KitTexture';
import { isKitConcept, KIT_CONCEPTS } from './kitVariants';
import { RecruitmentCallout } from './RecruitmentCallout';
import {
  CONCEPTS,
  type Concept,
  type Detail,
  DetailDialog,
  PrototypeFooter,
  PrototypeHeader,
  VisitSection,
} from './shared';

/** Shareable design study, with a separate visual language for each homepage proposal. */
export function DesignLab({ concept }: { concept: Concept }) {
  const { t } = useTranslation();
  const [compare, setCompare] = useState(false);
  const [detail, setDetail] = useState<Detail>(null);
  const kit = isKitConcept(concept);
  const Page = kit
    ? null
    : {
        journal: Journal,
        bench: Bench,
        house: House,
        club: Club,
        arcade: Arcade,
      }[concept];
  const playful = concept === 'club' || kit || concept === 'arcade';
  const presented = kit ? KIT_CONCEPTS : CONCEPTS.filter((id) => !isKitConcept(id));
  return (
    <div className="design-lab" data-ui>
      <aside className="design-toolbar" aria-label={t('designs.lab')}>
        <div className="design-lab-title">
          <span className="design-lab-dot" />
          {kit ? t('kit.lab') : t('designs.lab')}
        </div>
        <nav aria-label={t('designs.concepts')}>
          {presented.map((id, i) => (
            <Link
              key={id}
              to="/designs"
              search={{ concept: id }}
              aria-current={id === concept ? 'page' : undefined}
            >
              <span>0{i + 1}</span> {t(`designs.${id}.name`)}
            </Link>
          ))}
        </nav>
        <Link className="kit-archive-link" to="/designs" search={{ concept: kit ? 'club' : 'kit' }}>
          {kit ? t('kit.previous') : t('kit.latest')}
        </Link>
        <button type="button" className="design-compare-button" onClick={() => setCompare(true)}>
          {t('designs.compare')}
        </button>
        <div className="design-preferences">
          <LanguageSwitcher />
          <ThemeToggle />
        </div>
      </aside>
      <div className="design-study-caption">
        <p>{t('designs.demo')}</p>
        <Link to="/">
          {t('designs.current')} <ArrowUpRight aria-hidden="true" />
        </Link>
      </div>
      <div
        className="design-preview"
        data-concept={concept}
        data-playful={playful || undefined}
        data-kit={kit ? concept : undefined}
      >
        {kit && <KitTexture />}
        <PrototypeHeader onDetail={setDetail} recruitment={kit} />
        <main id="main">
          {kit ? (
            <Kit key={concept} concept={concept} />
          ) : (
            Page && (
              <Page key={concept} onDetail={setDetail} agenda={<EventBoard concept={concept} />} />
            )
          )}
          <CalendarDisclosure key={`${concept}-calendar`} concept={concept} />
          {kit ? <RecruitmentCallout /> : <VisitSection onDetail={setDetail} />}
        </main>
        <PrototypeFooter photos={!playful} />
      </div>
      <DetailDialog detail={detail} onClose={() => setDetail(null)} />
      <AppModal
        isOpen={compare}
        onOpenChange={setCompare}
        title={kit ? t('kit.lab') : t('designs.title')}
        description={t('designs.compareLead')}
        size="lg"
      >
        <div className="design-comparison">
          {presented.map((id, i) => (
            <section key={id}>
              <div className="design-comparison-title">
                <span>0{i + 1}</span>
                <h2>{t(`designs.${id}.name`)}</h2>
                {id === 'kit' && <small>{t('designs.recommendation')}</small>}
              </div>
              <p className="design-comparison-subtitle">{t(`designs.${id}.subtitle`)}</p>
              <dl>
                <dt>{t('designs.style')}</dt>
                <dd>{t(`designs.${id}.description`)}</dd>
                <dt>{t('designs.bestFor')}</dt>
                <dd>{t(`designs.${id}.reason`)}</dd>
                <dt>{t('designs.consider')}</dt>
                <dd>{t(`designs.${id}.tradeoff`)}</dd>
              </dl>
              <Link to="/designs" search={{ concept: id }} onClick={() => setCompare(false)}>
                {t(`designs.${id}.name`)} <ArrowUpRight aria-hidden="true" />
              </Link>
            </section>
          ))}
        </div>
        <a
          className="mt-6 inline-block text-sm underline"
          href="https://medium.com/design-bootcamp/how-to-stop-your-frontend-looking-ai-generated-efbb9681a6a2"
        >
          {t('designs.guide')}
        </a>
      </AppModal>
    </div>
  );
}
