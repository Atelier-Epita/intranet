import { createFileRoute, getRouteApi } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import styles from '../../layouts/Public.module.css';
import { pageHead } from '../../lib/head';

const publicRoute = getRouteApi('/_public');

export const Route = createFileRoute('/_public/confidentialite')({
  head: pageHead('privacy'),
  component: Privacy,
});

function Privacy() {
  const { t } = useTranslation();
  const { settings } = publicRoute.useLoaderData();
  const name = settings?.legal_name ?? t('common.appName');
  return (
    <div className={`container ${styles.page} ${styles.prose}`}>
      <h1>{t('privacy.title')}</h1>
      <h2>{t('privacy.controllerTitle')}</h2>
      <p>{t('privacy.controllerBody', { name })}</p>
      <h2>{t('privacy.dataTitle')}</h2>
      <p>{t('privacy.dataBody')}</p>
      <h2>{t('privacy.intranetTitle')}</h2>
      <p>{t('privacy.intranetBody')}</p>
      <h2>{t('privacy.rightsTitle')}</h2>
      <p>{t('privacy.rightsBody')}</p>
      {settings?.contact_email && (
        <p>
          <a href={`mailto:${settings.contact_email}`}>{settings.contact_email}</a>
        </p>
      )}
    </div>
  );
}
