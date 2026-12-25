import { cx } from '@ui/utils/cx';
import { useTranslation } from 'react-i18next';

/** Placeholder lines shown while content loads. */
export function Skeleton({ lines = 3, className }: { lines?: number; className?: string }) {
  const { t } = useTranslation();
  return (
    <div
      className={cx('flex flex-col gap-3 py-2', className)}
      role="status"
      aria-busy="true"
      data-ui
    >
      <span className="sr-only">{t('common.loading')}</span>
      {Array.from({ length: lines }, (_, i) => (
        <span
          // biome-ignore lint/suspicious/noArrayIndexKey: static placeholders.
          key={i}
          className="bg-tertiary h-4 animate-pulse rounded-md last:w-2/3"
          aria-hidden="true"
        />
      ))}
    </div>
  );
}
