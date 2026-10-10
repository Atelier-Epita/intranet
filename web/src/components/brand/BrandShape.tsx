import { cx } from '@ui/utils/cx';
import { JOIN_PATH, LOWER_PATHS, UPPER_PATHS } from './shapePaths';

const VIEW_BOXES = {
  full: '0 0 528.97 931.64',
  upper: '0 0 430 502',
  lower: '0 405 528.97 526.64',
};

const TONES = {
  yellow: 'text-brand-500',
  ink: 'text-primary',
  white: 'text-white',
  inherit: '',
};

export interface BrandShapeProps {
  /** Complete artwork, or one of its two angular fans. */
  part?: keyof typeof VIEW_BOXES;
  /** Ink adapts to light/dark mode; inherit uses the surrounding text colour. */
  tone?: keyof typeof TONES;
  className?: string;
}

/** Decorative, scalable Atelier linework. No shared SVG IDs or global styles. */
export function BrandShape({ part = 'full', tone = 'inherit', className }: BrandShapeProps) {
  return (
    <svg
      viewBox={VIEW_BOXES[part]}
      fill="none"
      stroke="currentColor"
      strokeWidth={2.77}
      aria-hidden="true"
      focusable="false"
      className={cx('pointer-events-none block select-none', TONES[tone], className)}
    >
      {part !== 'lower' && UPPER_PATHS.map((d) => <path key={d} d={d} />)}
      {part !== 'upper' && LOWER_PATHS.map((d) => <path key={d} d={d} />)}
      {part !== 'lower' && <path d={JOIN_PATH} strokeWidth={2.8} />}
    </svg>
  );
}
