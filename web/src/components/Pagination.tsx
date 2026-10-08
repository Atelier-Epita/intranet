import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { ArrowLeft, ArrowRight } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';

export interface PaginationProps {
  hasPrevious: boolean;
  hasNext: boolean;
  onPrevious: () => void;
  onNext: () => void;
  /** Optional current page number shown between the buttons. */
  page?: number;
  className?: string;
}

/** Cursor-based pagination (previous / next only, cursors are opaque). Untitled UI buttons. */
export function Pagination({
  hasPrevious,
  hasNext,
  onPrevious,
  onNext,
  page,
  className,
}: PaginationProps) {
  const { t } = useTranslation();
  if (!hasPrevious && !hasNext) return null;
  return (
    <nav
      className={cx('flex items-center justify-between gap-3 py-3', className)}
      aria-label={t('pagination.label')}
      data-ui
    >
      <Button
        color="secondary"
        size="sm"
        iconLeading={ArrowLeft}
        isDisabled={!hasPrevious}
        onPress={onPrevious}
      >
        <span className="max-sm:sr-only">{t('pagination.previous')}</span>
      </Button>
      {page !== undefined && (
        <span className="font-semibold text-secondary text-sm" aria-current="page">
          {page}
        </span>
      )}
      <Button
        color="secondary"
        size="sm"
        iconTrailing={ArrowRight}
        isDisabled={!hasNext}
        onPress={onNext}
      >
        <span className="max-sm:sr-only">{t('pagination.next')}</span>
      </Button>
    </nav>
  );
}
