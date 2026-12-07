import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Fingerprint04, ShieldTick } from '@untitledui/icons';
import { type FormEvent, type ReactNode, useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { startStepUp, verifyStepUp } from '../api/auth';
import { ApiError } from '../api/client';
import type { StepUpChallenge } from '../api/types';
import { TextInput } from '../components/form/fields';
import { Notice } from '../components/Notice';
import { AppModal } from '../components/overlay/AppModal';
import { Skeleton } from '../components/Skeleton';
import { problemCode } from '../lib/forms';
import {
  isRejectedProof,
  OTP_INPUT_LENGTH,
  otpCode,
  passkeyFailure,
  passkeysSupported,
  signWithPasskey,
} from '../lib/mfa';
import { useProblemMessage } from './ProblemAlert';
import { type StepUp, StepUpContext } from './stepUp';

type WebAuthnChallenge = NonNullable<StepUpChallenge['webauthn']>;

async function verifyPasskey({ challenge_id, options }: WebAuthnChallenge): Promise<void> {
  const credential = await signWithPasskey(options);
  return verifyStepUp({ kind: 'webauthn', challenge_id, credential });
}

interface StepUpDialogProps {
  onVerified: () => void;
  onCancel: () => void;
}

/** Second factor check with the passkey (WebAuthn assertion) or a TOTP code. */
function StepUpDialog({ onVerified, onCancel }: StepUpDialogProps) {
  const { t } = useTranslation();
  const problem = useProblemMessage();
  const [code, setCode] = useState('');
  const [codeError, setCodeError] = useState<string>();
  const codeField = useRef<HTMLDivElement>(null);
  // Single-use challenge: requested when the dialog opens, never refreshed behind the user's back
  // (static: the refresh following a successful step-up skips it).
  const challenge = useQuery({
    queryKey: ['auth', 'step-up'],
    queryFn: ({ signal }) => startStepUp(signal),
    gcTime: 0,
    staleTime: 'static',
    retry: false,
    refetchOnWindowFocus: false,
  });
  const passkey = useMutation({
    mutationFn: verifyPasskey,
    onSuccess: onVerified,
    // The gateway consumed the challenge: the next attempt needs a new one.
    onError: (err) => {
      if (err instanceof ApiError) void challenge.refetch();
    },
  });
  const totp = useMutation({
    mutationFn: (otp: string) => verifyStepUp({ kind: 'totp', code: otp }),
    onSuccess: onVerified,
  });
  const busy = passkey.isPending || totp.isPending;
  const refusedCode = isRejectedProof(totp.error) ? totp.error : undefined;
  const failure = passkey.error ?? (refusedCode ? null : totp.error);
  const notEnrolled = [challenge.error, failure].some((e) => problemCode(e) === 'mfa_not_enrolled');

  useEffect(() => {
    const input = refusedCode && codeField.current?.querySelector('input');
    if (!input) return;
    input.focus();
    input.select();
  }, [refusedCode]);

  function confirmWithPasskey(webauthn: WebAuthnChallenge) {
    setCodeError(undefined);
    totp.reset();
    passkey.mutate(webauthn);
  }

  function submitCode(e: FormEvent) {
    e.preventDefault();
    const otp = otpCode(code);
    setCodeError(otp ? undefined : 'otp');
    if (!otp || busy) return;
    passkey.reset();
    totp.mutate(otp);
  }

  function failureMessage(err: unknown): string {
    const prompt = err === passkey.error ? passkeyFailure(err) : undefined;
    return prompt ? t(`passkey.${prompt}`) : problem(err);
  }

  let body: ReactNode;
  if (notEnrolled) {
    body = <Notice role="status">{t('stepUp.notEnrolled')}</Notice>;
  } else if (challenge.isPending) {
    body = <Skeleton lines={2} />;
  } else if (!challenge.data) {
    body = (
      <Notice tone="warning" role="alert">
        <p>{problem(challenge.error)}</p>
        <Button color="secondary" size="sm" onPress={() => void challenge.refetch()}>
          {t('common.retry')}
        </Button>
      </Notice>
    );
  } else {
    const { methods, webauthn } = challenge.data;
    const passkeyOffered = methods.includes('webauthn') && webauthn !== undefined;
    const signer = passkeyOffered && passkeysSupported() ? webauthn : undefined;
    const totpOffered = methods.includes('totp');
    body = (
      <div className="flex flex-col gap-4">
        {signer && (
          <Button
            size="lg"
            iconLeading={Fingerprint04}
            className="w-full"
            autoFocus
            isLoading={passkey.isPending}
            showTextWhileLoading
            isDisabled={totp.isPending || challenge.isFetching}
            onPress={() => confirmWithPasskey(signer)}
          >
            {t('stepUp.passkey')}
          </Button>
        )}
        {passkeyOffered && !signer && <Notice tone="warning">{t('passkey.unsupported')}</Notice>}
        {passkeyOffered && totpOffered && (
          <p className="flex items-center gap-3 text-sm text-tertiary">
            <span className="h-px flex-1 bg-border-secondary" aria-hidden="true" />
            {t('stepUp.or')}
            <span className="h-px flex-1 bg-border-secondary" aria-hidden="true" />
          </p>
        )}
        {totpOffered && (
          <form noValidate onSubmit={submitCode} className="flex flex-col gap-3">
            <div ref={codeField}>
              <TextInput
                label={t('stepUp.code')}
                hint={t('stepUp.codeHint')}
                value={code}
                onChange={setCode}
                inputMode="numeric"
                autoComplete="one-time-code"
                maxLength={OTP_INPUT_LENGTH}
                error={codeError ?? (refusedCode ? 'otp_invalid' : undefined)}
                autoFocus={!signer}
                isRequired
              />
            </div>
            <Button
              type="submit"
              size="lg"
              color={signer ? 'secondary' : 'primary'}
              className="w-full"
              isLoading={totp.isPending}
              showTextWhileLoading
              isDisabled={passkey.isPending}
            >
              {t('stepUp.submit')}
            </Button>
          </form>
        )}
        {failure && (
          <Notice tone="warning" role="alert">
            {failureMessage(failure)}
          </Notice>
        )}
      </div>
    );
  }

  return (
    <AppModal
      isOpen
      onOpenChange={(open) => !open && !busy && onCancel()}
      title={t('stepUp.title')}
      description={t('stepUp.lead')}
      size="sm"
      footer={(close) => (
        <>
          <Button color="secondary" size="md" onPress={close} isDisabled={busy}>
            {t('ui.form.cancel')}
          </Button>
          {notEnrolled && (
            <Button
              size="md"
              iconLeading={ShieldTick}
              href="/app/profile?tab=security"
              onPress={onCancel}
              autoFocus
            >
              {t('stepUp.enrol')}
            </Button>
          )}
        </>
      )}
    >
      {body}
    </AppModal>
  );
}

/** Provides `useStepUp()`; mounted once by the app shell (and by `renderApp` in tests). */
export function StepUpProvider({ children }: { children: ReactNode }) {
  const client = useQueryClient();
  const [open, setOpen] = useState(false);
  const pending = useRef<Promise<boolean> | null>(null);
  const resolver = useRef<((ok: boolean) => void) | null>(null);

  const stepUp = useCallback<StepUp>(() => {
    pending.current ??= new Promise<boolean>((resolve) => {
      resolver.current = resolve;
    });
    setOpen(true);
    return pending.current;
  }, []);

  function settle(ok: boolean) {
    resolver.current?.(ok);
    resolver.current = null;
    pending.current = null;
    setOpen(false);
    // Sensitive reads refused before the step-up can now succeed.
    if (ok) void client.invalidateQueries();
  }

  return (
    <StepUpContext.Provider value={stepUp}>
      {children}
      {open && <StepUpDialog onVerified={() => settle(true)} onCancel={() => settle(false)} />}
    </StepUpContext.Provider>
  );
}
