import { cx } from '@ui/utils/cx';

/** Thin completion bar; `label` names it for assistive technologies. */
export function ProgressBar({
  percent,
  label,
  className,
}: {
  percent: number;
  label: string;
  className?: string;
}) {
  return (
    <div
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={percent}
      className={cx('h-2 overflow-hidden rounded-full bg-secondary', className)}
    >
      <div className="h-full rounded-full bg-brand-solid" style={{ width: `${percent}%` }} />
    </div>
  );
}
