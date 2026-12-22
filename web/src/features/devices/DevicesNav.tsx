import { useTranslation } from 'react-i18next';
import { HubNav } from '../../components/HubLayout';

/** Sub-navigation of the devices module (machines, label queue). */
export function DevicesNav() {
  const { t } = useTranslation();
  return (
    <HubNav
      className="mb-4"
      label={t('devices.navLabel')}
      tabs={[
        { to: '/app/devices', label: t('devices.sections.list'), exact: true },
        { to: '/app/devices/labels', label: t('devices.sections.labels'), exact: false },
      ]}
    />
  );
}
