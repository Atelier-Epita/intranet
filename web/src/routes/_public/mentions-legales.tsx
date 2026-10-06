import { createFileRoute, getRouteApi } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import styles from '../../layouts/Public.module.css';
import { pageHead } from '../../lib/head';

const publicRoute = getRouteApi('/_public');

export const Route = createFileRoute('/_public/mentions-legales')({
  head: pageHead('legal'),
  component: LegalNotice,
});

function LegalNotice() {
  const { t } = useTranslation();
  const { settings: s } = publicRoute.useLoaderData();
  return (
    <div className={`container ${styles.page} ${styles.prose}`}>
      <h1>{t('legal.title')}</h1>
      {!s ? (
        <p className="alert">{t('common.unavailable')}</p>
      ) : (
        <>
          <h2>{t('legal.publisherTitle')}</h2>
          <p>
            <strong>{s.legal_name}</strong> ({s.association_name})
          </p>
          <dl>
            <dt>{t('legal.address')}</dt>
            <dd>{s.address}</dd>
            <dt>{t('legal.rna')}</dt>
            <dd>{s.rna}</dd>
            <dt>{t('legal.siret')}</dt>
            <dd>{s.siret}</dd>
            <dt>{t('legal.email')}</dt>
            <dd>
              <a href={`mailto:${s.contact_email}`}>{s.contact_email}</a>
            </dd>
            <dt>{t('legal.director')}</dt>
            <dd>{s.publication_director}</dd>
          </dl>
          <h2>{t('legal.hostTitle')}</h2>
          <p>
            <strong>{s.host_name}</strong>
          </p>
          <dl>
            <dt>{t('legal.address')}</dt>
            <dd>{s.host_address}</dd>
            <dt>{t('legal.phone')}</dt>
            <dd>
              <a href={`tel:${s.host_phone.replace(/\s/g, '')}`}>{s.host_phone}</a>
            </dd>
          </dl>
        </>
      )}
      <h2>{t('legal.ipTitle')}</h2>
      <p>{t('legal.ipBody')}</p>
    </div>
  );
}
