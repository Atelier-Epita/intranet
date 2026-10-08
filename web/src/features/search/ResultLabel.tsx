import { useTranslation } from 'react-i18next';
import type { SearchResult } from '../../api/types';
import { typeIcon, typeLabelKey } from './results';
import styles from './Search.module.css';

/** Icon, title and subtitle of a search result (untitled results show a neutral label). */
export function ResultLabel({
  item,
  showType = false,
}: {
  item: SearchResult;
  showType?: boolean;
}) {
  const { t } = useTranslation();
  return (
    <>
      <span className={styles.icon} aria-hidden="true">
        {typeIcon(item.type)}
      </span>
      <span className={styles.text}>
        <span className={styles.title}>{item.title || t('search.untitled')}</span>
        {(showType || item.subtitle) && (
          <span className={styles.subtitle}>
            {showType && <span className={styles.type}>{t(typeLabelKey(item.type))}</span>}
            {showType && item.subtitle ? ' · ' : null}
            {item.subtitle}
          </span>
        )}
      </span>
    </>
  );
}
