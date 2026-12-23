import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { PenTool02, RefreshCw01 } from '@untitledui/icons';
import { useCallback, useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import {
  getDocumentSession,
  refreshDocumentSignature,
  requestDocumentSignature,
} from '../../api/documents';
import type { DocumentToSign } from '../../api/documentTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { FileButton } from '../../components/FileButton';
import { toast } from '../../components/toast';
import { SigningPad } from '../signing/SigningPad';
import { useSigningPoll } from '../signing/useSigningPoll';
import { documentKeys, storeMyDocument } from './queries';

export interface SignDocumentProps {
  doc: DocumentToSign;
  /** The signature could not be prepared (Documenso down, for instance). */
  onFailure?: () => void;
}

/** Reads and signs a document: what changed, the PDF, then the signing page. */
export function SignDocument({ doc, onFailure }: SignDocumentProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const start = useMutation({
    mutationFn: () => requestDocumentSignature(doc.id),
    onSuccess: (d) => storeMyDocument(client, d),
    onError: onFailure,
  });
  return (
    <div className="flex flex-col gap-4">
      {doc.state === 'outdated' && (
        <p className="text-sm">
          {t('documents.sign.outdated', { version: doc.current.number })}
          {doc.current.change_note && (
            <span className="mt-1 block whitespace-pre-line text-tertiary">
              {doc.current.change_note}
            </span>
          )}
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <FileButton id={doc.current.file_id} label={t('documents.read')} />
        {!doc.pending && (
          <Button
            size="sm"
            iconLeading={PenTool02}
            isLoading={start.isPending}
            showTextWhileLoading
            onPress={() => start.mutate()}
          >
            {t('documents.sign.start')}
          </Button>
        )}
      </div>
      {start.isError && <ProblemAlert error={start.error} />}
      {doc.pending && <PendingDocument doc={doc} onFailure={onFailure} />}
    </div>
  );
}

function PendingDocument({ doc, onFailure }: SignDocumentProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const session = useQuery({
    queryKey: documentKeys.session(doc.id),
    queryFn: ({ signal }) => getDocumentSession(doc.id, signal),
    staleTime: 5 * 60_000,
    gcTime: 0,
    retry: false,
  });
  const refresh = useMutation({
    mutationFn: () => refreshDocumentSignature(doc.id),
    onSuccess: (d) => {
      storeMyDocument(client, d);
      if (d.state === 'signed') toast.success(t('documents.sign.done', { title: d.title }));
      else if (!d.pending) toast.info(t('documents.sign.declined'));
    },
  });
  const { mutate, isPending } = refresh;
  const refreshNow = useCallback(() => {
    if (!isPending) mutate();
  }, [mutate, isPending]);
  useSigningPoll(refreshNow);

  // Without session the request may be closed already: its outcome is read once.
  const failed = session.isError;
  const reported = useRef(false);
  useEffect(() => {
    if (!failed || reported.current) return;
    reported.current = true;
    mutate();
    onFailure?.();
  }, [failed, mutate, onFailure]);

  return (
    <div className="flex flex-col gap-3">
      <QueryState query={session} lines={4}>
        {(s) => (
          <SigningPad
            session={s}
            label={t('documents.sign.frame', { title: doc.title })}
            scanHint={t('documents.sign.scan')}
            initialMode="here"
            onOutcome={refreshNow}
          />
        )}
      </QueryState>
      <div className="flex flex-wrap items-center gap-3">
        <Button size="sm" color="secondary" iconLeading={RefreshCw01} onPress={refreshNow}>
          {t('signing.check')}
        </Button>
        <p className="text-sm text-tertiary" aria-live="polite">
          {t('documents.sign.waiting')}
        </p>
      </div>
      {refresh.isError && <ProblemAlert error={refresh.error} />}
    </div>
  );
}
