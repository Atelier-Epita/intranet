import { useTranslation } from 'react-i18next';
import { useSession } from '../../app/SessionContext';
import { HubLayout } from '../../components/HubLayout';
import { SALES_SECTIONS } from './access';

/** Sales hub: sections filtered by permissions. */
export function SalesLayout() {
  const { t } = useTranslation();
  const { can } = useSession();
  return (
    <HubLayout
      title={t('app.modules.sales')}
      navLabel={t('sales.navLabel')}
      tabs={SALES_SECTIONS.filter((s) => can(s.permission)).map(({ key, to }) => ({
        to,
        label: t(`sales.sections.${key}`),
        exact: true,
      }))}
    />
  );
}
