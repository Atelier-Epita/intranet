import type { ReactNode } from 'react';
import styles from './InfoBubble.module.css';

/** Disclosure documenting a format (e.g. CSV import); keyboard and screen reader friendly. */
export function InfoBubble({ label, children }: { label: string; children: ReactNode }) {
  return (
    <details className={styles.bubble}>
      <summary>
        <span aria-hidden="true" className={styles.icon}>
          i
        </span>
        {label}
      </summary>
      <div className={styles.body}>{children}</div>
    </details>
  );
}
