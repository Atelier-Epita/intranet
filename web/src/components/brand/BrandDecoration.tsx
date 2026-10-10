import { cx } from '@ui/utils/cx';
import { BrandShape, type BrandShapeProps } from './BrandShape';

const PLACEMENTS = {
  right: '-right-16 top-1/2 -translate-y-1/2',
  'top-right': '-right-12 -top-20',
  'bottom-right': '-right-12 -bottom-20',
  'top-left': '-left-12 -top-20',
  'bottom-left': '-left-12 -bottom-20',
};
const SIZES = { sm: 'w-48', md: 'w-72', lg: 'w-[28rem]' };
const INTENSITIES = { subtle: 'opacity-[0.14]', soft: 'opacity-25', accent: 'opacity-40' };

export interface BrandDecorationProps extends BrandShapeProps {
  placement?: keyof typeof PLACEMENTS;
  size?: keyof typeof SIZES;
  /** Keep accent for large dark hero areas; subtle is the default for content surfaces. */
  intensity?: keyof typeof INTENSITIES;
  mirrored?: boolean;
}

/** Place inside a relative container, beneath its relative z-10 content. Clips only the artwork. */
export function BrandDecoration({
  placement = 'top-right',
  size = 'md',
  intensity = 'subtle',
  part = 'full',
  tone = 'yellow',
  mirrored = false,
  className,
}: BrandDecorationProps) {
  return (
    <div
      aria-hidden="true"
      className={cx(
        'pointer-events-none absolute inset-0 select-none overflow-hidden rounded-[inherit]',
        className,
      )}
    >
      <BrandShape
        part={part}
        tone={tone}
        className={cx(
          'absolute h-auto max-w-none',
          PLACEMENTS[placement],
          SIZES[size],
          INTENSITIES[intensity],
          mirrored && '-scale-x-100',
        )}
      />
    </div>
  );
}
