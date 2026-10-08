import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { PreferencesForm } from './PreferencesForm';
import { WebhooksSection } from './WebhooksSection';

/** Anchor of the profile notification settings (`/app/profile#notifications`). */
export const SETTINGS_ANCHOR = 'notifications';

/** Profile section: notification preferences and personal webhooks. */
export function NotificationSettings() {
  const { t } = useTranslation();
  const ref = useRef<HTMLElement>(null);
  useEffect(() => {
    // The section renders after the profile data: scroll to it when linked with its anchor.
    if (window.location.hash === `#${SETTINGS_ANCHOR}`) ref.current?.scrollIntoView?.();
  }, []);
  return (
    <section
      ref={ref}
      id={SETTINGS_ANCHOR}
      className="section"
      aria-labelledby="notification-settings-title"
    >
      <h2 id="notification-settings-title">{t('notifications.prefs.title')}</h2>
      <p className="muted">{t('notifications.prefs.lead')}</p>
      <PreferencesForm />
      <WebhooksSection scope="user" />
    </section>
  );
}
