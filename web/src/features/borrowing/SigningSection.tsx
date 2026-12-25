import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit05, RefreshCw01 } from '@untitledui/icons';
import { useCallback, useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { getSigning, refreshSigning, withdrawSigning } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { ApiError } from '../../api/client';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { toast } from '../../components/toast';
import { SigningPad } from '../signing/SigningPad';
import { useSigningPoll } from '../signing/useSigningPoll';
import { PanelSection } from './PanelSection';
import { borrowingKeys } from './queries';
import { useCancelSheet, useSheetAction } from './useSheetAction';

interface SigningSectionProps {
  sheet: Sheet;
  /** Called before the sheet goes back to draft because the user withdrew the request. */
  onWithdraw?: () => void;
}

/** Signature of a sheet awaiting it: embedded signing page or QR code for the borrower's phone. */
export function SigningSection({ sheet, onWithdraw }: SigningSectionProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const session = useQuery({
    queryKey: ['borrowing', 'signing', sheet.id],
    queryFn: ({ signal }) => getSigning(sheet.id, signal),
    staleTime: 5 * 60_000,
    gcTime: 0,
    retry: false,
  });
  // The creator of a sheet does not sign for its member borrower.
  const refused = session.error instanceof ApiError && session.error.status === 403;
  const refresh = useSheetAction(sheet, () => refreshSigning(sheet.id));
  const withdraw = useSheetAction(sheet, () => withdrawSigning(sheet.id), onWithdraw);
  const cancel = useCancelSheet(sheet);

  useSigningPoll(() => {
    void client.invalidateQueries({ queryKey: borrowingKeys.sheet(sheet.id), exact: true });
  });
  const refreshNow = refresh.mutate;
  const onOutcome = useCallback(() => refreshNow(), [refreshNow]);

  return (
    <PanelSection title={t('borrowing.sign.waitingTitle')}>
      {refused ? (
        <p className="text-sm">
          {t('borrowing.sign.borrowerOnly', { name: sheet.borrower.display_name })}
        </p>
      ) : (
        <QueryState query={session} lines={4}>
          {(s) => (
            <SigningPad
              session={s}
              label={t('borrowing.sign.frameTitle')}
              scanHint={t('borrowing.sign.scan', { name: sheet.borrower.display_name })}
              onOutcome={onOutcome}
            />
          )}
        </QueryState>
      )}
      <p className="text-tertiary text-sm" aria-live="polite">
        {t('borrowing.sign.waiting')}
      </p>
      <div className="flex flex-wrap gap-2">
        <Button
          size="md"
          color="secondary"
          iconLeading={RefreshCw01}
          isLoading={refresh.isPending}
          onPress={() => refresh.mutate()}
        >
          {t('signing.check')}
        </Button>
        <Button
          size="md"
          color="secondary"
          iconLeading={Edit05}
          isLoading={withdraw.isPending}
          onPress={async () => {
            const ok = await confirm({
              title: t('borrowing.sign.edit'),
              description: t('borrowing.sign.editConfirm'),
              confirmLabel: t('borrowing.sign.edit'),
            });
            if (ok) withdraw.mutate();
          }}
        >
          {t('borrowing.sign.edit')}
        </Button>
        <Button
          size="md"
          color="secondary-destructive"
          isLoading={cancel.isPending}
          onPress={cancel.ask}
        >
          {t('borrowing.cancel')}
        </Button>
      </div>
      {[refresh, withdraw, cancel].map((m, i) =>
        // biome-ignore lint/suspicious/noArrayIndexKey: fixed list of mutations
        m.isError ? <ProblemAlert key={i} error={m.error} /> : null,
      )}
    </PanelSection>
  );
}

/**
 * Toasts the outcome when a sheet leaves `awaiting_signature` while it is displayed; call the
 * returned function when the user withdraws the request (no "declined" toast then).
 */
export function useSigningOutcome(sheet: Sheet): () => void {
  const { t } = useTranslation();
  const previous = useRef(sheet.status);
  const withdrawn = useRef(false);
  useEffect(() => {
    const was = previous.current;
    previous.current = sheet.status;
    if (was !== 'awaiting_signature' || sheet.status === was) return;
    if (sheet.status === 'pending_approval') toast.success(t('borrowing.sign.done'));
    else if (sheet.status === 'draft' && !withdrawn.current)
      toast.info(t('borrowing.sign.declined'));
    withdrawn.current = false;
  }, [sheet.status, t]);
  return () => {
    withdrawn.current = true;
  };
}
