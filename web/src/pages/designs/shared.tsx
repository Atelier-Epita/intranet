import { Link } from '@tanstack/react-router';
import { ArrowDown, ArrowUpRight } from '@untitledui/icons';
import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { Logo } from '../../components/Logo';
import { AppModal } from '../../components/overlay/AppModal';
import { POLES, type Pole } from '../../features/site/poles';

export const CONCEPTS = [
  'kit',
  'kit-grid',
  'kit-print',
  'club',
  'arcade',
  'journal',
  'bench',
  'house',
] as const;
export type Concept = (typeof CONCEPTS)[number];
export { POLES, type Pole };
export type Detail = Pole | 'visit' | null;
export interface ConceptProps {
  onDetail: (detail: Detail) => void;
  agenda?: ReactNode;
}

export function PrototypeHeader({
  onDetail,
  recruitment,
}: ConceptProps & { recruitment?: boolean }) {
  const { t } = useTranslation();
  return (
    <header className="design-header design-wrap">
      <a href="#main" aria-label="L'Atelier" className="design-logo">
        <Logo />
      </a>
      <span className="design-header-caption">{t('designs.association')}</span>
      <nav aria-label={t('designs.navigation')}>
        <a href="#workshops">{t('designs.nav.workshops')}</a>
        <a href="#agenda">{t('designs.nav.agenda')}</a>
        {recruitment ? (
          <Link to="/recruitment">{t('kit.join')}</Link>
        ) : (
          <button type="button" onClick={() => onDetail('visit')}>
            {t('designs.nav.visit')}
          </button>
        )}
      </nav>
      <Link to="/login" className="design-member">
        {t('designs.nav.login')} <ArrowUpRight aria-hidden="true" />
      </Link>
    </header>
  );
}

export function HeroActions({ onDetail }: ConceptProps) {
  const { t } = useTranslation();
  return (
    <div className="design-actions">
      <button type="button" className="design-button" onClick={() => onDetail('visit')}>
        {t('designs.firstVisit')} <ArrowUpRight aria-hidden="true" />
      </button>
      <a href="#agenda" className="design-text-link">
        {t('designs.seeWeek')} <ArrowDown aria-hidden="true" />
      </a>
    </div>
  );
}

export function WorkshopList({ onDetail, concept }: ConceptProps & { concept: Concept }) {
  const { t } = useTranslation();
  return (
    <section id="workshops" className="design-workshops design-wrap design-section">
      <div className="design-section-intro">
        <p className="design-eyebrow">01 / {t('designs.nav.workshops')}</p>
        <h2>{t(`designs.${concept}.poles`)}</h2>
        <p>{t('designs.polesLead')}</p>
      </div>
      <ol className="design-pole-list">
        {POLES.map((pole, i) => (
          <li key={pole}>
            <button type="button" onClick={() => onDetail(pole)}>
              <span className="design-pole-number">0{i + 1}</span>
              <span>
                <strong>{t(`home.poles.${pole}.name`)}</strong>
                <span className="design-pole-description">
                  {t(`home.poles.${pole}.description`)}
                </span>
              </span>
              <ArrowUpRight aria-hidden="true" />
            </button>
          </li>
        ))}
      </ol>
    </section>
  );
}

export function VisitSection({ onDetail }: ConceptProps) {
  const { t } = useTranslation();
  return (
    <section id="visit" className="design-visit design-wrap design-section">
      <div>
        <p className="design-eyebrow">03 / {t('designs.nav.visit')}</p>
        <h2>{t('designs.visitTitle')}</h2>
        <p>{t('designs.visitBody')}</p>
      </div>
      <div className="design-visit-action">
        <p>{t('designs.places')}</p>
        <button type="button" className="design-button" onClick={() => onDetail('visit')}>
          {t('designs.firstVisit')} <ArrowUpRight aria-hidden="true" />
        </button>
      </div>
    </section>
  );
}

export function PrototypeFooter({ photos = true }: { photos?: boolean }) {
  const { t } = useTranslation();
  return (
    <footer className="design-footer design-wrap">
      <div>
        <Logo className="design-footer-logo" />
        <p>{t('designs.footer')}</p>
      </div>
      {photos ? (
        <div className="design-photo-credits">
          <p>{t('designs.credits')}</p>
          <a href="https://images.unsplash.com/photo-1504917595217-d4dc5ebe6122">
            {t('designs.photoOne')}
          </a>
          <span aria-hidden="true"> / </span>
          <a href="https://images.unsplash.com/photo-1452860606245-08befc0ff44b">
            {t('designs.photoTwo')}
          </a>
        </div>
      ) : (
        <p>{t('designs.play.footer')}</p>
      )}
    </footer>
  );
}

export function DetailDialog({ detail, onClose }: { detail: Detail; onClose: () => void }) {
  const { t } = useTranslation();
  if (!detail) return null;
  return (
    <AppModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={detail === 'visit' ? t('designs.visitDialog') : t(`home.poles.${detail}.name`)}
      description={t('designs.demo')}
    >
      <p className="text-lg">
        {detail === 'visit' ? t('designs.visitInstructions') : t(`designs.poleDetails.${detail}`)}
      </p>
      {detail !== 'visit' && <p className="mt-4 text-sm">{t('designs.poleDemo')}</p>}
      <Link to="/events" className="mt-6 inline-flex items-center gap-2 font-bold underline">
        {t('designs.realAgenda')} <ArrowUpRight className="size-4" aria-hidden="true" />
      </Link>
    </AppModal>
  );
}
