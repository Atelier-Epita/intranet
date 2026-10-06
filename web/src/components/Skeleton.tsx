import { useTranslation } from 'react-i18next';
import styles from './Skeleton.module.css';

/** Placeholder lines shown while content loads. */
export function Skeleton({ lines = 3 }: { lines?: number }) {
  const { t } = useTranslation();
  return (
    <div className={styles.skeleton} role="status" aria-busy="true">
      <span className="visually-hidden">{t('common.loading')}</span>
      {Array.from({ length: lines }, (_, i) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: static placeholders.
        <span key={i} className={styles.line} aria-hidden="true" />
      ))}
    </div>
  );
}
