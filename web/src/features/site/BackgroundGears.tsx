import type { CSSProperties } from 'react';
import { outline } from './Gear';

/** Shared tooth size, so that any two of these gears can mesh. */
const MODULE = 12;
const DRIVER = 30;
const PINION = 14;

/** Where each pair sits (background.css) and the bearing of the pinion, clockwise from the top. */
const PAIRS = [
  { corner: 'top', bearing: 235 },
  { corner: 'bottom', bearing: 65 },
] as const;

function Wheel({ teeth, phase }: { teeth: number; phase: number }) {
  const radius = (MODULE * teeth) / 2;
  return (
    // A bigger wheel turns proportionally slower, which keeps the teeth meshed.
    <g className="bg-wheel" style={{ '--teeth': teeth } as CSSProperties}>
      <g transform={`rotate(${phase})`}>
        <path d={outline(teeth, radius - MODULE, radius + 0.8 * MODULE)} />
        <circle r={radius * 0.7} />
        <circle r={radius * 0.18} />
        <path d={`M0 ${-radius * 0.7}V${radius * 0.7}M${-radius * 0.7} 0H${radius * 0.7}`} />
      </g>
    </g>
  );
}

/** Decorative gear pairs behind the public pages, on wide screens only. */
export function BackgroundGears() {
  const distance = (MODULE * (DRIVER + PINION)) / 2;
  return (
    <div className="bg-gears" aria-hidden="true">
      {PAIRS.map(({ corner, bearing }) => {
        const angle = (bearing * Math.PI) / 180;
        return (
          <svg
            key={corner}
            data-corner={corner}
            width="1"
            height="1"
            aria-hidden="true"
            focusable="false"
          >
            <Wheel teeth={DRIVER} phase={bearing} />
            <g
              transform={`translate(${distance * Math.sin(angle)} ${-distance * Math.cos(angle)})`}
            >
              {/* A gap faces the driver's tooth. */}
              <Wheel teeth={PINION} phase={bearing + 180 + 180 / PINION} />
            </g>
          </svg>
        );
      })}
    </div>
  );
}
