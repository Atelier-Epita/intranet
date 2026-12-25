import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Fingerprint04, Passcode, ShieldTick } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { deleteMyMfaFactor, listMyMfaFactors } from '../../api/authz';
import type { MfaFactor } from '../../api/authzTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useStepUpRetry } from '../../app/stepUp';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { Notice } from '../../components/Notice';
import { useConfirmDelete } from '../../components/overlay/ConfirmDialog';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { StatusBadge } from '../../components/StatusBadge';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { passkeysSupported } from '../../lib/mfa';
import { usePagedList } from '../../lib/usePagedList';
import { authzKeys } from '../authz/queries';
import { PasskeyEnrolModal } from './PasskeyEnrolModal';
import { TotpEnrolModal } from './TotpEnrolModal';

/** The caller's second factors: passkey and TOTP enrolment (modals), list and deletion. */
export function TwoFactorSection() {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const confirmDelete = useConfirmDelete();
  const retry = useStepUpRetry();
  const passkey = useRouteOverlay('mfa-passkey');
  const totp = useRouteOverlay('mfa-totp');
  const supported = passkeysSupported();
  const list = usePagedList(authzKeys.myMfa, {}, listMyMfaFactors, { limit: null });
  const refresh = () => client.invalidateQueries({ queryKey: authzKeys.myMfa });
  const remove = useMutation({
    // Deletion always needs a fresh step-up: the dialog opens, then the call is retried.
    mutationFn: (id: string) => retry(() => deleteMyMfaFactor(id)),
    onSuccess: () => {
      toast.success(t('profile.mfa.deleted'));
      return refresh();
    },
  });

  async function onDelete(factor: MfaFactor) {
    const ok = await confirmDelete(
      t('profile.mfa.delete'),
      t('profile.mfa.deleteConfirm', { name: factor.name }),
      t('profile.mfa.delete'),
    );
    if (ok) remove.mutate(factor.id);
  }

  function added(close: () => void, message: string) {
    close();
    toast.success(message);
    void refresh();
  }

  const date = (iso?: string) => (iso ? formatDateTime(iso, i18n.language) : undefined);
  const columns: Column<MfaFactor>[] = [
    { id: 'name', header: t('profile.mfa.name'), isRowHeader: true, cell: (f) => f.name },
    {
      id: 'kind',
      header: t('profile.mfa.kind'),
      cell: (f) => (
        <StatusBadge tone={f.kind === 'webauthn' ? 'brand' : 'blue'} dot={false}>
          {t(`profile.mfa.kinds.${f.kind}`)}
        </StatusBadge>
      ),
    },
    {
      id: 'created',
      header: t('profile.mfa.createdAt'),
      hideBelow: 'sm',
      cell: (f) => date(f.created_at),
    },
    {
      id: 'used',
      header: t('profile.mfa.lastUsed'),
      hideBelow: 'md',
      cell: (f) => date(f.last_used_at) ?? t('profile.mfa.never'),
    },
  ];

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <p className="text-tertiary min-w-0 flex-1 basis-64 text-sm">{t('profile.mfa.lead')}</p>
        <div className="flex flex-wrap gap-2">
          <Button
            size="sm"
            iconLeading={Fingerprint04}
            isDisabled={!supported}
            onPress={() => passkey.open()}
          >
            {t('profile.mfa.addPasskey')}
          </Button>
          <Button size="sm" color="secondary" iconLeading={Passcode} onPress={() => totp.open()}>
            {t('profile.mfa.addTotp')}
          </Button>
        </div>
      </div>
      {!supported && <Notice tone="warning">{t('passkey.unsupported')}</Notice>}
      {remove.isError && (
        <ProblemAlert error={remove.error} onRetry={() => remove.mutate(remove.variables)} />
      )}
      <DataTable
        label={t('profile.mfa.title')}
        columns={columns}
        {...list}
        getRowId={(f) => f.id}
        empty={
          <EmptyState
            compact
            icon={ShieldTick}
            title={t('profile.mfa.empty')}
            description={t('profile.mfa.emptyHint')}
          />
        }
        rowActions={(f) => [
          {
            id: 'delete',
            label: t('profile.mfa.delete'),
            destructive: true,
            onAction: () => void onDelete(f),
          },
        ]}
      />
      {passkey.isOpen && supported && (
        <PasskeyEnrolModal
          onClose={passkey.close}
          onAdded={() => added(passkey.close, t('profile.mfa.passkey.added'))}
        />
      )}
      {totp.isOpen && (
        <TotpEnrolModal
          onClose={totp.close}
          onAdded={() => added(totp.close, t('profile.mfa.totp.added'))}
        />
      )}
    </div>
  );
}
