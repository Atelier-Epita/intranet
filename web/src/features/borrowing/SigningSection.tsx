import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Copy01, Edit05, LinkExternal01, RefreshCw01 } from '@untitledui/icons';
import { useEffect, useId, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { cancelSheet, getSigning, refreshSigning, withdrawSigning } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useConfirm } from '../../components/overlay/ConfirmDialog';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { toast } from '../../components/toast';
import { PanelSection } from './PanelSection';
import { borrowingKeys } from './queries';
import { embedOutcome, embedSigningUrl, signingOrigin } from './signing';

/** Delay between two reads of the sheet while the borrower signs elsewhere. */
const POLL_MS = 4000;

type Mode = 'here' | 'phone';

export interface SigningSectionProps {
  sheet: Sheet;
  /** Called before the sheet goes back to draft because the user withdrew the request. */
  onWithdraw?: () => void;
}

/** Signature of a sheet awaiting it: embedded signing page or QR code for the borrower's phone. */
export function SigningSection({ sheet, onWithdraw }: SigningSectionProps) {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const confirm = useConfirm();
  const prefix = useId();
  const [chosen, setChosen] = useState<Mode | null>(null);
  const [preferred, setPreferred] = useState<Mode>('here');
  // On a computer the borrower rather signs on their phone; on a phone, right here.
  useEffect(() => {
    if (window.matchMedia?.('(min-width: 768px)').matches) setPreferred('phone');
  }, []);
  const mode: Mode = chosen ?? preferred;
  const session = useQuery({
    queryKey: ['borrowing', 'signing', sheet.id],
    queryFn: ({ signal }) => getSigning(sheet.id, signal),
    staleTime: 5 * 60_000,
    gcTime: 0,
    retry: false,
  });
  const save = (next: Sheet) => {
    client.setQueryData(borrowingKeys.sheet(sheet.id), next);
    void client.invalidateQueries({ queryKey: borrowingKeys.lists() });
  };
  const refresh = useMutation({ mutationFn: () => refreshSigning(sheet.id), onSuccess: save });
  const withdraw = useMutation({
    mutationFn: () => withdrawSigning(sheet.id),
    onSuccess: (next) => {
      onWithdraw?.();
      save(next);
    },
  });
  const cancel = useMutation({ mutationFn: () => cancelSheet(sheet.id), onSuccess: save });

  // The borrower may sign on another device: read the sheet again until it leaves this status.
  useEffect(() => {
    const timer = window.setInterval(() => {
      if (document.visibilityState === 'visible') {
        void client.invalidateQueries({ queryKey: borrowingKeys.sheet(sheet.id), exact: true });
      }
    }, POLL_MS);
    return () => window.clearInterval(timer);
  }, [client, sheet.id]);

  const origin = session.data ? signingOrigin(session.data) : null;
  const refreshNow = refresh.mutate;
  useEffect(() => {
    if (!origin) return;
    const onMessage = (e: MessageEvent) => {
      if (embedOutcome(e, origin)) refreshNow();
    };
    window.addEventListener('message', onMessage);
    return () => window.removeEventListener('message', onMessage);
  }, [origin, refreshNow]);

  return (
    <PanelSection title={t('borrowing.sign.waitingTitle')}>
      <Tabs
        label={t('borrowing.sign.waitingTitle')}
        idPrefix={prefix}
        value={mode}
        onChange={setChosen}
        tabs={[
          { key: 'here', label: t('borrowing.sign.here') },
          { key: 'phone', label: t('borrowing.sign.phone') },
        ]}
      />
      <div {...tabPanelProps(prefix, mode)} className="outline-hidden">
        <QueryState query={session} lines={4}>
          {(s) =>
            mode === 'here' ? (
              <iframe
                title={t('borrowing.sign.frameTitle')}
                src={embedSigningUrl(s, i18n.language)}
                className="h-[75dvh] min-h-[480px] w-full rounded-xl bg-white ring-1 ring-secondary"
                allow="clipboard-write"
              />
            ) : (
              <PhoneSigning qr={s.qr} url={s.signing_url} name={sheet.borrower.display_name} />
            )
          }
        </QueryState>
      </div>
      <p className="text-sm text-tertiary" aria-live="polite">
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
          {t('borrowing.sign.check')}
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
          onPress={async () => {
            const ok = await confirm({
              title: t('borrowing.cancel'),
              description: t('borrowing.cancelConfirm'),
              confirmLabel: t('borrowing.cancel'),
              destructive: true,
            });
            if (ok) cancel.mutate();
          }}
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

function PhoneSigning({ qr, url, name }: { qr: string; url: string; name: string }) {
  const { t } = useTranslation();
  return (
    <div className="flex flex-col items-center gap-4 text-center">
      <img
        src={qr}
        alt={t('borrowing.sign.qrAlt')}
        width={256}
        height={256}
        className="size-64 max-w-full rounded-xl bg-white p-2 ring-1 ring-secondary [image-rendering:pixelated]"
      />
      <p className="max-w-sm text-sm">{t('borrowing.sign.scan', { name })}</p>
      <div className="flex flex-wrap justify-center gap-2">
        <Button
          size="sm"
          color="secondary"
          iconLeading={Copy01}
          onPress={() =>
            void navigator.clipboard
              ?.writeText(url)
              .then(() => toast.success(t('borrowing.sign.copied')))
          }
        >
          {t('borrowing.sign.copy')}
        </Button>
        <Button
          size="sm"
          color="secondary"
          iconLeading={LinkExternal01}
          href={url}
          target="_blank"
          rel="noopener noreferrer"
        >
          {t('borrowing.sign.open')}
        </Button>
      </div>
    </div>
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
