import { useId } from 'react';
import { useTranslation } from 'react-i18next';
import styles from './AppShell.module.css';
import { usePopover } from './usePopover';

/** In-app notification center entry point (placeholder, no browser push). */
export function NotificationBell() {
  const { t } = useTranslation();
  const { open, toggle, ref } = usePopover<HTMLDivElement>();
  const panelId = useId();
  return (
    <div className={styles.popover} ref={ref}>
      <button
        type="button"
        className={styles.iconButton}
        aria-expanded={open}
        aria-controls={panelId}
        onClick={toggle}
      >
        <svg
          width="20"
          height="20"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          aria-hidden="true"
        >
          <path d="M18 8a6 6 0 1 0-12 0c0 7-3 9-3 9h18s-3-2-3-9M13.7 21a2 2 0 0 1-3.4 0" />
        </svg>
        <span className="visually-hidden">{t('notifications.label')}</span>
      </button>
      <div id={panelId} className={styles.panel} hidden={!open}>
        <h2 className={styles.panelTitle}>{t('notifications.label')}</h2>
        <p className="muted">{t('notifications.empty')}</p>
      </div>
    </div>
  );
}
