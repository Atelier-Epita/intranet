import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { HubLayout } from '../../components/HubLayout';
import { visibleFinanceSections } from './access';

/** Finance hub: sections filtered by permissions. */
export function FinanceLayout() {
  const { t } = useTranslation();
  const { can } = useSession();
  return (
    <HubLayout
      title={t('app.modules.finance')}
      navLabel={t('finance.navLabel')}
      tabs={visibleFinanceSections(can).map(({ key, to }) => ({
        to,
        label: t(`finance.sections.${key}`),
        exact: key === 'dashboard',
      }))}
    />
  );
}
