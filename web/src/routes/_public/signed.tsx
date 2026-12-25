import { createFileRoute } from '@tanstack/react-router';
import { CheckCircle } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { PUBLIC_H1, PUBLIC_WRAP } from '../../layouts/publicStyles';
import { pageHead } from '../../lib/head';

export const Route = createFileRoute('/_public/signed')({
  head: pageHead('signed'),
  component: Signed,
});

/** Landing page shown after signing a document on another device (no account). */
function Signed() {
  const { t } = useTranslation();
  return (
    <div className={`${PUBLIC_WRAP} flex flex-col items-center gap-4 py-16 text-center`} data-ui>
      <CheckCircle aria-hidden className="text-success-primary size-12" />
      <h1 className={PUBLIC_H1}>{t('signed.title')}</h1>
      <p className="max-w-prose text-lg">{t('signed.lead')}</p>
    </div>
  );
}
