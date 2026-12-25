import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { PenTool02, RefreshCw01 } from '@untitledui/icons';
import { useCallback } from 'react';
import { useTranslation } from 'react-i18next';
import {
  getSignatureStatus,
  refreshSignature,
  requestSignature,
  withdrawSignature,
} from '../../api/finance';
import type { Quote, SignatureInput, SignatureStatus } from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { formatDateTime } from '../../lib/dates';
import { SigningPad } from '../signing/SigningPad';
import { useSigningPoll } from '../signing/useSigningPoll';
import { capable } from './access';
import { useDocModal } from './overlays';
import { financeKeys } from './queries';
import { Callout, FileButton, PanelSection } from './ui';
import { useStoreDoc } from './useStoreDoc';

interface SignatureProps {
  doc: Quote;
}

/** Electronic signature of a quote: request, progress and signed copy. */
export function SignatureSection({ doc }: SignatureProps) {
  const { t, i18n } = useTranslation();
  const modal = useDocModal('signature');
  const { signature, signing } = doc;
  const canRequest = capable(doc, 'request_signature', false);
  if (!signature && !signing && !canRequest) return null;
  return (
    <PanelSection
      title={t('finance.signature.title')}
      actions={
        canRequest && (
          <Button size="sm" iconLeading={PenTool02} onPress={() => modal.open()}>
            {t('finance.signature.request')}
          </Button>
        )
      }
    >
      {canRequest && <p className="text-tertiary text-sm">{t('finance.signature.lead')}</p>}
      {signing &&
        (capable(doc, 'sign', false) ? (
          <PendingSignature doc={doc} />
        ) : (
          <Callout>{t('finance.signature.waiting')}</Callout>
        ))}
      {signature && (
        <div className="flex flex-col gap-3">
          <p className="text-sm">
            {t('finance.signature.signedAt', {
              date: formatDateTime(signature.signed_at, i18n.language),
            })}
          </p>
          <div className="flex flex-wrap gap-2">
            <FileButton id={signature.file_id} label={t('finance.signature.signedPdf')} />
            {signature.certificate_file_id && (
              <FileButton
                id={signature.certificate_file_id}
                label={t('finance.signature.certificate')}
              />
            )}
          </div>
        </div>
      )}
      {canRequest && modal.isOpen && <RequestModal doc={doc} onClose={modal.close} />}
    </PanelSection>
  );
}

function RequestModal({ doc, onClose }: SignatureProps & { onClose: () => void }) {
  const { t } = useTranslation();
  const store = useStoreDoc('quotes');
  const [v, set] = useFormValues({ customer_name: '' });
  const { errors, modal } = useFormSave<SignatureInput, Quote>({
    validate: () => ({
      input: {
        customer_name: v.customer_name.trim() || undefined,
      },
    }),
    save: (input) => requestSignature(doc.id, input),
    success: t('finance.signature.requested'),
    onSaved: (saved) => {
      void store(saved);
      onClose();
    },
  });
  const field = bindFields(v, set, errors);
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('finance.signature.request')}
      description={t('finance.signature.lead')}
      submitLabel={t('finance.signature.send')}
    >
      <TextInput
        label={t('finance.signature.customerName')}
        hint={t('finance.signature.customerHint')}
        maxLength={120}
        {...field('customer_name')}
      />
    </FormModal>
  );
}

function PendingSignature({ doc }: SignatureProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const store = useStoreDoc('quotes');
  const dialog = useActionDialog();
  const detail = financeKeys.detail('quotes', doc.id);
  const status = useQuery({
    queryKey: [...detail, 'signature'],
    queryFn: ({ signal }) => getSignatureStatus(doc.id, signal),
    gcTime: 0,
    retry: false,
  });
  const refresh = useMutation({
    mutationFn: () => refreshSignature(doc.id),
    onSuccess: (saved) => {
      void store(saved);
      void status.refetch();
    },
  });
  // The customer may be on another device: the quote changes once they answered.
  useSigningPoll(() => void client.invalidateQueries({ queryKey: detail }));
  const refreshNow = refresh.mutate;
  const onOutcome = useCallback(() => refreshNow(), [refreshNow]);

  return (
    <div className="flex flex-col gap-3">
      <QueryState query={status} lines={4}>
        {(s) => <Signers status={s} onOutcome={onOutcome} />}
      </QueryState>
      <p className="text-tertiary text-sm" aria-live="polite">
        {t('finance.signature.waiting')}
      </p>
      <div className="flex flex-wrap gap-2">
        <Button
          size="sm"
          color="secondary"
          iconLeading={RefreshCw01}
          isLoading={refresh.isPending}
          onPress={() => refresh.mutate()}
        >
          {t('signing.check')}
        </Button>
        <Button
          size="sm"
          color="secondary-destructive"
          onPress={() =>
            dialog.ask({
              title: t('finance.signature.withdraw'),
              description: t('finance.signature.withdrawConfirm'),
              confirmLabel: t('finance.signature.withdraw'),
              destructive: true,
              run: async () => store(await withdrawSignature(doc.id)),
            })
          }
        >
          {t('finance.signature.withdraw')}
        </Button>
      </div>
      {refresh.isError && <ProblemAlert error={refresh.error} />}
      {dialog.element}
    </div>
  );
}

function Signers({ status, onOutcome }: { status: SignatureStatus; onOutcome: () => void }) {
  const { t } = useTranslation();
  const signer = status.signers[0];
  if (signer?.signed_at) {
    return <Callout tone="success">{t('finance.signature.customerSigned')}</Callout>;
  }
  if (!signer?.session) return null;
  return (
    <SigningPad
      session={signer.session}
      label={t('finance.signature.customer')}
      scanHint={t('finance.signature.scan')}
      onOutcome={onOutcome}
    />
  );
}
