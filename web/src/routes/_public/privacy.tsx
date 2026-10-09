import { createFileRoute, getRouteApi } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { PublicContactEmail } from '../../components/PublicContactEmail';
import { PROSE, PUBLIC_H1, PUBLIC_WRAP } from '../../layouts/publicStyles';
import { pageHead } from '../../lib/head';

const publicRoute = getRouteApi('/_public');

export const Route = createFileRoute('/_public/privacy')({
  head: pageHead('privacy'),
  component: Privacy,
});

function Privacy() {
  const { t } = useTranslation();
  const { settings } = publicRoute.useLoaderData();
  const name = settings?.legal_name ?? t('common.appName');
  return (
    <div className={`${PUBLIC_WRAP} py-12`} data-ui>
      <div className={PROSE}>
        <h1 className={`${PUBLIC_H1} mb-8`}>{t('privacy.title')}</h1>
        <h2>{t('privacy.controllerTitle')}</h2>
        <p>{t('privacy.controllerBody', { name })}</p>
        <h2>{t('privacy.dataTitle')}</h2>
        <p>{t('privacy.dataBody')}</p>
        <h2>{t('privacy.intranetTitle')}</h2>
        <p>{t('privacy.intranetBody')}</p>
        <h2>{t('privacy.rightsTitle')}</h2>
        <p>{t('privacy.rightsBody')}</p>
        {settings?.contact_email_image && (
          <p>
            <PublicContactEmail settings={settings} />
          </p>
        )}
      </div>
    </div>
  );
}
