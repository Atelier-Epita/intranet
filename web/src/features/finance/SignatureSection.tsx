import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { PenTool02, RefreshCw01 } from '@untitledui/icons';
import { useCallback, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  getSignatureStatus,
  refreshSignature,
  requestSignature,
  type SignableKind,
  withdrawSignature,
} from '../../api/finance';
import type {
  Invoice,
  Quote,
  SignatureInput,
  SignatureStatus,
  SignerRole,
} from '../../api/financeTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { FormModal } from '../../components/form/FormModal';
import { TextInput } from '../../components/form/fields';
import { bindFields, useFormValues } from '../../components/form/formValues';
import { useFormSave } from '../../components/form/useFormSave';
import { useActionDialog } from '../../components/overlay/useActionDialog';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { formatDateTime } from '../../lib/dates';
import { SigningPad } from '../signing/SigningPad';
import { useSigningPoll } from '../signing/useSigningPoll';
import { capable } from './access';
import { useDocModal } from './overlays';
import { financeKeys } from './queries';
import { Callout, FileButton, PanelSection } from './ui';
import { useStoreDoc } from './useStoreDoc';

interface SignatureProps {
  kind: SignableKind;
  doc: Quote | Invoice;
}

/** Electronic signature of a quote or an issued invoice: request, progress and signed copy. */
export function SignatureSection({ kind, doc }: SignatureProps) {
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
      {canRequest && <p className="text-sm text-tertiary">{t(`finance.signature.lead.${kind}`)}</p>}
      {signing &&
        (capable(doc, 'sign', false) ? (
          <PendingSignature kind={kind} doc={doc} />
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
      {canRequest && modal.isOpen && <RequestModal kind={kind} doc={doc} onClose={modal.close} />}
    </PanelSection>
  );
}

function RequestModal({ kind, doc, onClose }: SignatureProps & { onClose: () => void }) {
  const { t } = useTranslation();
  const store = useStoreDoc(kind);
  const [v, set] = useFormValues({ customer_name: '', atelier_name: '' });
  const { errors, modal } = useFormSave<SignatureInput, Quote | Invoice>({
    validate: () => ({
      input: {
        customer_name: v.customer_name.trim() || undefined,
        atelier_name: v.atelier_name.trim() || undefined,
      },
    }),
    save: (input) => requestSignature(kind, doc.id, input),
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
      description={t(`finance.signature.lead.${kind}`)}
      submitLabel={t('finance.signature.send')}
    >
      <TextInput
        label={t('finance.signature.customerName')}
        hint={t('finance.signature.customerHint')}
        maxLength={120}
        {...field('customer_name')}
      />
      {kind === 'invoices' && (
        <TextInput
          label={t('finance.signature.atelierName')}
          hint={t('finance.signature.atelierHint')}
          maxLength={120}
          {...field('atelier_name')}
        />
      )}
    </FormModal>
  );
}

function PendingSignature({ kind, doc }: SignatureProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const store = useStoreDoc(kind);
  const dialog = useActionDialog();
  const detail = financeKeys.detail(kind, doc.id);
  const status = useQuery({
    queryKey: [...detail, 'signature'],
    queryFn: ({ signal }) => getSignatureStatus(kind, doc.id, signal),
    gcTime: 0,
    retry: false,
  });
  const refresh = useMutation({
    mutationFn: () => refreshSignature(kind, doc.id),
    onSuccess: (saved) => {
      void store(saved);
      void status.refetch();
    },
  });
  // The signers may be on other devices: the document changes once everyone answered.
  useSigningPoll(() => void client.invalidateQueries({ queryKey: detail }));
  const refreshNow = refresh.mutate;
  const onOutcome = useCallback(() => refreshNow(), [refreshNow]);

  return (
    <div className="flex flex-col gap-3">
      <QueryState query={status} lines={4}>
        {(s) => <Signers status={s} onOutcome={onOutcome} />}
      </QueryState>
      <p className="text-sm text-tertiary" aria-live="polite">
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
              run: async () => store(await withdrawSignature(kind, doc.id)),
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

/** One tab per signer when there are several; the first one who has not signed is shown first. */
function Signers({ status, onOutcome }: { status: SignatureStatus; onOutcome: () => void }) {
  const { t } = useTranslation();
  const prefix = useId();
  const [chosen, setChosen] = useState<SignerRole | null>(null);
  const { signers } = status;
  const signer =
    signers.find((s) => s.role === chosen) ?? signers.find((s) => !s.signed_at) ?? signers[0];
  if (!signer) return null;
  const label = t(`finance.signature.roles.${signer.role}`);
  const content = signer.signed_at ? (
    <Callout tone="success">{t('finance.signature.roleSigned')}</Callout>
  ) : signer.session ? (
    <SigningPad
      key={signer.role}
      session={signer.session}
      label={label}
      scanHint={t(`finance.signature.scan.${signer.role}`)}
      initialMode={signer.role === 'atelier' ? 'here' : undefined}
      onOutcome={onOutcome}
    />
  ) : (
    <Callout>{t('finance.signature.otherRequester')}</Callout>
  );
  if (signers.length === 1) return content;
  return (
    <div className="flex flex-col gap-3">
      <Tabs
        label={t('finance.signature.signers')}
        idPrefix={prefix}
        value={signer.role}
        onChange={setChosen}
        tabs={signers.map((s) => ({
          key: s.role,
          label: t(`finance.signature.roles.${s.role}`),
        }))}
      />
      <div {...tabPanelProps(prefix, signer.role)} className="outline-hidden">
        {content}
      </div>
    </div>
  );
}
