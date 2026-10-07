import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import styles from './NarrowSearch.module.css';

export interface NarrowSearchProps {
  value: string;
  onChange: (value: string) => void;
  /** Number of items currently shown, announced to screen readers. */
  count?: number;
  label?: string;
  placeholder?: string;
}

/** Search field filtering the list rendered below it in place (no results menu). */
export function NarrowSearch({ value, onChange, count, label, placeholder }: NarrowSearchProps) {
  const { t } = useTranslation();
  const id = useId();
  return (
    <search className={styles.narrow}>
      <label htmlFor={id} className="visually-hidden">
        {label ?? t('narrowSearch.label')}
      </label>
      <input
        id={id}
        type="search"
        className={`input ${styles.input}`}
        value={value}
        placeholder={placeholder ?? t('narrowSearch.placeholder')}
        autoComplete="off"
        onChange={(e) => onChange(e.target.value)}
      />
      {count !== undefined && (
        <output className={styles.count} htmlFor={id} aria-live="polite">
          {t('narrowSearch.count', { count })}
        </output>
      )}
    </search>
  );
}

/** Case and accent insensitive match used to filter lists client-side. */
export function matchesQuery(text: string, query: string): boolean {
  const normalize = (s: string) =>
    s
      .normalize('NFD')
      .replace(/\p{Diacritic}/gu, '')
      .toLowerCase();
  return normalize(text).includes(normalize(query.trim()));
}
