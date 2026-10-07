import { useTranslation } from 'react-i18next';
import styles from './Pagination.module.css';

export interface PaginationProps {
  hasPrevious: boolean;
  hasNext: boolean;
  onPrevious: () => void;
  onNext: () => void;
  /** Optional current page number shown between the buttons. */
  page?: number;
}

/** Cursor-based pagination (previous / next only, cursors are opaque). */
export function Pagination({ hasPrevious, hasNext, onPrevious, onNext, page }: PaginationProps) {
  const { t } = useTranslation();
  if (!hasPrevious && !hasNext) return null;
  return (
    <nav className={styles.pagination} aria-label={t('pagination.label')}>
      <button type="button" className="button" disabled={!hasPrevious} onClick={onPrevious}>
        <span aria-hidden="true">←</span> {t('pagination.previous')}
      </button>
      {page !== undefined && (
        <span className={styles.page} aria-current="page">
          {page}
        </span>
      )}
      <button type="button" className="button" disabled={!hasNext} onClick={onNext}>
        {t('pagination.next')} <span aria-hidden="true">→</span>
      </button>
    </nav>
  );
}
