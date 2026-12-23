import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useTranslation } from 'react-i18next';
import { Notice } from '../../components/Notice';
import { myDocumentsQuery } from './queries';

/** Reminds the member of the documents they still have to sign; silent otherwise. */
export function DocumentsReminder() {
  const { t } = useTranslation();
  const { data } = useQuery(myDocumentsQuery);
  const count = data?.items.filter((d) => d.state !== 'signed').length ?? 0;
  if (count === 0) return null;
  return (
    <Notice tone="warning" role="note" className="mb-6">
      <p>{t('documents.reminder', { count })}</p>
      <Link to="/app/documents" className="font-semibold underline">
        {t('documents.see')}
      </Link>
    </Notice>
  );
}
