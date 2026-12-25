import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import type { DocumentToSign, SignState } from '../../api/documentTypes';
import { QueryState } from '../../app/QueryState';
import { Card } from '../../components/Card';
import { EmptyState } from '../../components/EmptyState';
import { FileButton } from '../../components/FileButton';
import { PageHeader } from '../../components/PageHeader';
import { StatusBadge, type StatusTone } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { myDocumentsQuery } from './queries';
import { SignDocument } from './SignDocument';

const TONES: Record<SignState, StatusTone> = {
  required: 'warning',
  outdated: 'warning',
  signed: 'success',
};

/** Documents of the member (`/app/documents`): what to sign, and their signed copies. */
export function MyDocumentsPage() {
  const { t } = useTranslation();
  const query = useQuery({ ...myDocumentsQuery, refetchOnMount: 'always' });
  return (
    <section aria-labelledby="documents-title" data-ui>
      <PageHeader
        titleId="documents-title"
        title={t('documents.title')}
        description={t('documents.lead')}
      />
      <QueryState query={query} lines={6}>
        {({ items }) =>
          items.length === 0 ? (
            <EmptyState title={t('documents.empty')} />
          ) : (
            <div className="flex max-w-4xl flex-col gap-4">
              {items.map((doc) => (
                <DocumentCard key={doc.id} doc={doc} />
              ))}
            </div>
          )
        }
      </QueryState>
    </section>
  );
}

function DocumentCard({ doc }: { doc: DocumentToSign }) {
  const { t, i18n } = useTranslation();
  const { signature } = doc;
  return (
    <Card
      title={doc.title}
      description={t('documents.version', { number: doc.current.number })}
      action={
        <StatusBadge tone={TONES[doc.state]}>{t(`documents.states.${doc.state}`)}</StatusBadge>
      }
    >
      <div className="flex flex-col gap-4">
        {doc.state !== 'signed' && <SignDocument doc={doc} />}
        {signature && (
          <div className="flex flex-col gap-3">
            <p className="text-tertiary text-sm">
              {t('documents.signedOn', {
                version: signature.version,
                date: formatDateTime(signature.signed_at, i18n.language),
              })}
            </p>
            <div className="flex flex-wrap gap-2">
              {doc.state === 'signed' && (
                <FileButton id={doc.current.file_id} label={t('documents.read')} />
              )}
              {signature.file_id && (
                <FileButton id={signature.file_id} label={t('documents.signedPdf')} />
              )}
              {signature.certificate_file_id && (
                <FileButton id={signature.certificate_file_id} label={t('documents.certificate')} />
              )}
            </div>
          </div>
        )}
      </div>
    </Card>
  );
}
