import { PauseCircle, PlayCircle } from '@untitledui/icons';
import { type CSSProperties, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Logo } from '../../components/Logo';
import { PlanetGear, RingGear, SunGear } from './Gear';
import { PoleIllustration } from './PoleIllustration';
import { PoleSheet } from './PoleSheet';
import { POLES, type Pole } from './poles';

/** Node centres on the orbit, in percent of the ring, clockwise from the top. */
const SEATS = [
  [50, 18.5],
  [77.28, 34.25],
  [77.28, 65.75],
  [50, 81.5],
  [22.72, 65.75],
  [22.72, 34.25],
] as const;

/** Shown on wide screens until a pole is picked, so the page is alive on arrival. */
const FEATURED: Pole = 'printing_3d';

export interface PoleOrbitProps {
  selected: Pole | null;
  onSelect: (pole: Pole | null) => void;
}

/** The six poles orbiting the association; the picked one is described beside the orbit. */
export function PoleOrbit({ selected, onSelect }: PoleOrbitProps) {
  const { t } = useTranslation();
  const [paused, setPaused] = useState(false);
  const shown = selected ?? FEATURED;
  const root = useRef<HTMLFieldSetElement>(null);
  const previous = useRef(selected);

  // Phones swap the gears for the sheet: keep keyboard and screen reader focus on what is shown.
  useEffect(() => {
    const before = previous.current;
    previous.current = selected;
    if (before === selected || !window.matchMedia?.('(max-width: 1023px)').matches) return;
    if (selected && !before) root.current?.querySelector<HTMLElement>('.pole-sheet h2')?.focus();
    if (!selected && before) {
      root.current?.querySelector<HTMLElement>(`[data-pole="${before}"]`)?.focus();
    }
  }, [selected]);

  return (
    <fieldset ref={root} className="pole-orbit" data-paused={paused || undefined}>
      <legend className="sr-only">{t('site.polesTitle')}</legend>
      <div className="orbit-area">
        <div className="orbit-ring">
          <RingGear />
          <SunGear />
          <div className="orbit-hub">
            <Logo className="block h-auto w-3/4" title={t('common.logoAlt')} />
          </div>
          <div className="orbit-seats">
            {POLES.map((pole, i) => (
              <button
                key={pole}
                type="button"
                data-pole={pole}
                aria-pressed={selected === pole}
                data-featured={(!selected && shown === pole) || undefined}
                onClick={() => onSelect(selected === pole ? null : pole)}
                className="orbit-node"
                style={{ left: `${SEATS[i]?.[0]}%`, top: `${SEATS[i]?.[1]}%` } as CSSProperties}
              >
                <span className="orbit-bubble">
                  <PlanetGear />
                  <span className="orbit-label">
                    <span className="pole-icon block w-1/2" aria-hidden="true">
                      <PoleIllustration pole={pole} label="" compact />
                    </span>
                    <span>{t(`home.poles.${pole}.name`)}</span>
                  </span>
                </span>
              </button>
            ))}
          </div>
        </div>
        <button
          type="button"
          onClick={() => setPaused((value) => !value)}
          className="orbit-pause"
          aria-label={t(paused ? 'site.playMotion' : 'site.pauseMotion')}
        >
          {paused ? <PlayCircle aria-hidden="true" /> : <PauseCircle aria-hidden="true" />}
        </button>
      </div>

      <div className="orbit-detail" data-preview={selected ? undefined : true} aria-live="polite">
        <p className="orbit-hint text-ink-muted text-md">{t('site.pickPole')}</p>
        <PoleSheet
          pole={shown}
          onSelect={onSelect}
          paused={paused}
          onTogglePause={() => setPaused((value) => !value)}
        />
      </div>
    </fieldset>
  );
}
