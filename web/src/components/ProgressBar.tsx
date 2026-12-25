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
      className={cx('bg-secondary h-2 overflow-hidden rounded-full', className)}
    >
      <div className="bg-brand-solid h-full rounded-full" style={{ width: `${percent}%` }} />
    </div>
  );
}
