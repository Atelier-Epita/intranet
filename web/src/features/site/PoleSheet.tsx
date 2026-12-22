import { ArrowLeft, ArrowRight, PauseCircle, PlayCircle, XClose } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { PoleScene } from './PoleScene';
import { PoleActions, PoleSwitcher } from './PoleSheetExtras';
import { POLES, type Pole } from './poles';

export interface PoleSheetProps {
  pole: Pole;
  onSelect: (pole: Pole | null) => void;
  paused: boolean;
  onTogglePause: () => void;
}

/** Workshop sheet of the picked pole: drawing, description and pole to pole controls. */
export function PoleSheet({ pole, onSelect, paused, onTogglePause }: PoleSheetProps) {
  const { t } = useTranslation();
  const name = t(`home.poles.${pole}.name`);
  const index = POLES.indexOf(pole);
  const step = (by: number) => onSelect(POLES[(index + by + POLES.length) % POLES.length] ?? null);

  return (
    <>
      <article className="pole-sheet">
        <div className="sheet-art">
          <PoleScene key={pole} pole={pole} label={name} />
        </div>
        <div className="sheet-text">
          <h2
            tabIndex={-1}
            className="font-bold text-2xl text-ink leading-none tracking-[-0.035em]"
          >
            {name}
          </h2>
          <p className="mt-2 text-pretty text-ink-muted text-sm">{t(`site.poles.${pole}`)}</p>
        </div>
        <PoleActions pole={pole} />
        <div className="sheet-bar">
          <span className="sheet-step">
            {t('site.poleCount', { current: index + 1, total: POLES.length })}
          </span>
          <button
            type="button"
            className="sheet-pause"
            onClick={onTogglePause}
            aria-label={t(paused ? 'site.playMotion' : 'site.pauseMotion')}
          >
            {paused ? <PlayCircle aria-hidden="true" /> : <PauseCircle aria-hidden="true" />}
          </button>
          <button
            type="button"
            className="sheet-step"
            onClick={() => step(-1)}
            aria-label={t('site.prevPole')}
          >
            <ArrowLeft aria-hidden="true" />
          </button>
          <button
            type="button"
            className="sheet-step"
            onClick={() => step(1)}
            aria-label={t('site.nextPole')}
          >
            <ArrowRight aria-hidden="true" />
          </button>
          <button
            type="button"
            className="sheet-close"
            onClick={() => onSelect(null)}
            aria-label={t('site.closePole')}
          >
            <XClose aria-hidden="true" />
          </button>
        </div>
      </article>
      <PoleSwitcher pole={pole} onSelect={onSelect} />
    </>
  );
}
