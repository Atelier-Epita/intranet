import { createFileRoute, getRouteApi } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { DetailList } from '../../components/DetailList';
import { PublicContactEmail } from '../../components/PublicContactEmail';
import { PROSE, PUBLIC_H1, PUBLIC_WRAP } from '../../layouts/publicStyles';
import { pageHead } from '../../lib/head';

const publicRoute = getRouteApi('/_public');

export const Route = createFileRoute('/_public/legal-notice')({
  head: pageHead('legal'),
  component: LegalNotice,
});

function LegalNotice() {
  const { t } = useTranslation();
  const { settings: s } = publicRoute.useLoaderData();
  return (
    <div className={`${PUBLIC_WRAP} py-12`} data-ui>
      <div className={PROSE}>
        <h1 className={`${PUBLIC_H1} mb-8`}>{t('legal.title')}</h1>
        {!s ? (
          <p
            role="alert"
            className="bg-warning-primary ring-warning_subtle rounded-xl p-4 text-sm ring-1"
          >
            {t('common.unavailable')}
          </p>
        ) : (
          <>
            <h2>{t('legal.publisherTitle')}</h2>
            <p>
              <strong className="text-primary">{s.legal_name}</strong> ({s.association_name})
            </p>
            <DetailList
              items={[
                { label: t('legal.address'), value: s.address, wide: true },
                { label: t('legal.rna'), value: s.rna },
                { label: t('legal.siret'), value: s.siret },
                {
                  label: t('legal.email'),
                  value: s.contact_email_image ? <PublicContactEmail settings={s} /> : '—',
                },
                { label: t('legal.director'), value: s.publication_director },
              ]}
            />
            <h2>{t('legal.hostTitle')}</h2>
            <p>
              <strong className="text-primary">{s.host_name}</strong>
            </p>
            <DetailList
              items={[
                { label: t('legal.address'), value: s.host_address, wide: true },
                {
                  label: t('legal.phone'),
                  value: <a href={`tel:${s.host_phone.replace(/\s/g, '')}`}>{s.host_phone}</a>,
                },
              ]}
            />
          </>
        )}
        <h2>{t('legal.ipTitle')}</h2>
        <p>{t('legal.ipBody')}</p>
      </div>
    </div>
  );
}
