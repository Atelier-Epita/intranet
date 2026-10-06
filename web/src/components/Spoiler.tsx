import { type ReactNode, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import styles from './Spoiler.module.css';

export interface SpoilerProps {
  /** Accessible name of the hidden value (e.g. "API key"). */
  label: string;
  children: ReactNode;
}

/** Hides a sensitive value until explicitly revealed. Content is not rendered while hidden. */
export function Spoiler({ label, children }: SpoilerProps) {
  const { t } = useTranslation();
  const [shown, setShown] = useState(false);
  const id = useId();
  return (
    <div className={styles.spoiler}>
      <div id={id} className={styles.value} aria-live="polite">
        {shown ? (
          children
        ) : (
          <span className={styles.mask} title={t('spoiler.hidden')}>
            <span aria-hidden="true">••••••••</span>
            <span className="visually-hidden">{t('spoiler.hidden')}</span>
          </span>
        )}
      </div>
      <button
        type="button"
        className="button"
        aria-controls={id}
        aria-expanded={shown}
        onClick={() => setShown((s) => !s)}
      >
        {shown ? t('spoiler.hide') : t('spoiler.show')}{' '}
        <span className="visually-hidden">{label}</span>
      </button>
    </div>
  );
}
