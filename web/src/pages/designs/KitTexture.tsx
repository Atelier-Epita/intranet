import { useId } from 'react';

/** Repeating paper grain, drafting lines and halftone dots; no gradients or moving texture. */
export function KitTexture() {
  const id = useId();
  return (
    <svg className="kit-texture" width="100%" height="100%" aria-hidden="true" focusable="false">
      <defs>
        <filter id={`${id}-grain`} x="0" y="0" width="100%" height="100%">
          <feTurbulence
            type="fractalNoise"
            baseFrequency="0.75"
            numOctaves="3"
            stitchTiles="stitch"
          />
          <feColorMatrix type="saturate" values="0" />
        </filter>
        <pattern id={`${id}-paper`} width="180" height="180" patternUnits="userSpaceOnUse">
          <rect width="180" height="180" filter={`url(#${id}-grain)`} opacity="0.1" />
        </pattern>
        <pattern id={`${id}-grid`} width="32" height="32" patternUnits="userSpaceOnUse">
          <path d="M32 0H0V32" fill="none" stroke="currentColor" strokeWidth="0.5" opacity="0.15" />
        </pattern>
        <pattern id={`${id}-dots`} width="12" height="12" patternUnits="userSpaceOnUse">
          <circle cx="2" cy="2" r="0.7" fill="currentColor" opacity="0.18" />
        </pattern>
      </defs>
      <rect width="100%" height="100%" fill={`url(#${id}-paper)`} />
      <rect className="kit-grid-texture" width="100%" height="100%" fill={`url(#${id}-grid)`} />
      <rect className="kit-dot-texture" width="100%" height="100%" fill={`url(#${id}-dots)`} />
    </svg>
  );
}
