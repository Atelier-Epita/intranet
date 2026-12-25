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

/** Delays quoted by these statements are the defaults of the services. */
const COOKIES = [
  'privacy.cookies.session',
  'privacy.cookies.login',
  'privacy.cookies.prefs',
] as const;
const PURPOSES = [
  'privacy.purposes.members',
  'privacy.purposes.borrowing',
  'privacy.purposes.finance',
  'privacy.purposes.security',
  'privacy.purposes.optional',
] as const;
const RECIPIENTS = [
  'privacy.recipients.google',
  'privacy.recipients.discord',
  'privacy.recipients.ign',
  'privacy.recipients.documenso',
  'privacy.recipients.mail',
  'privacy.recipients.bank',
  'privacy.recipients.assistant',
  'privacy.recipients.host',
] as const;
const RETENTION = [
  'privacy.retention.member',
  'privacy.retention.idPhoto',
  'privacy.retention.identity',
  'privacy.retention.loanSheet',
  'privacy.retention.finance',
  'privacy.retention.files',
  'privacy.retention.logs',
] as const;

type Statement = (typeof COOKIES | typeof PURPOSES | typeof RECIPIENTS | typeof RETENTION)[number];

function Statements({ keys }: { keys: readonly Statement[] }) {
  const { t } = useTranslation();
  return (
    <ul className="mb-4 list-disc pl-6">
      {keys.map((key) => (
        <li key={key}>{t(key)}</li>
      ))}
    </ul>
  );
}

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
        <h2>{t('privacy.publicTitle')}</h2>
        <p>{t('privacy.publicBody')}</p>
        <h2>{t('privacy.cookiesTitle')}</h2>
        <p>{t('privacy.cookiesBody')}</p>
        <Statements keys={COOKIES} />
        <p>{t('privacy.cookiesLocal')}</p>
        <h2>{t('privacy.purposesTitle')}</h2>
        <Statements keys={PURPOSES} />
        <h2>{t('privacy.recipientsTitle')}</h2>
        <p>{t('privacy.recipientsBody')}</p>
        <Statements keys={RECIPIENTS} />
        <p>{t('privacy.transfers')}</p>
        <h2>{t('privacy.retentionTitle')}</h2>
        <Statements keys={RETENTION} />
        <h2>{t('privacy.rightsTitle')}</h2>
        <p>{t('privacy.rightsBody')}</p>
        {settings?.contact_email_image && (
          <p>
            <PublicContactEmail settings={settings} />
          </p>
        )}
        <p>{t('privacy.complaint')}</p>
      </div>
    </div>
  );
}
