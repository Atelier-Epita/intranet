import { useTranslation } from 'react-i18next';
import { Card } from '../../components/Card';
import { PreferencesForm } from './PreferencesForm';
import { WebhooksSection } from './WebhooksSection';

/** Anchor of the profile notification settings (`/app/profile#notifications`). */
export const SETTINGS_ANCHOR = 'notifications';

/** Profile tab: notification preferences and personal webhooks. */
export function NotificationSettings() {
  const { t } = useTranslation();
  return (
    <div id={SETTINGS_ANCHOR} className="flex flex-col gap-6">
      <Card title={t('notifications.prefs.title')} description={t('notifications.prefs.lead')}>
        <PreferencesForm />
      </Card>
      <Card>
        <WebhooksSection scope="user" />
      </Card>
    </div>
  );
}
