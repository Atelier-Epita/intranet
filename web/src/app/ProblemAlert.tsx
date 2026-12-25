import { AlertCircle, CheckCircle } from '@untitledui/icons';
import type { i18n as I18n } from 'i18next';
import { useLayoutEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../api/client';
import { useSession } from './SessionContext';
import { useStepUp } from './stepUp';
import { useAdminMode } from './useAdminMode';

function messageKey(err: unknown, i18n: I18n): string {
  if (!(err instanceof ApiError)) return 'generic';
  if (err.code && i18n.exists(`problem.${err.code}`)) return err.code;
  if (err.status === 403) return 'forbidden';
  if (err.status === 404) return 'not_found';
  if (err.status === 409) return 'conflict';
  if (err.status === 422) return 'validation_failed';
  if (err.status === 429) return 'rate_limited';
  if (err.status === 503) return 'service_unavailable';
  return 'generic';
}

/** Translated one-line message of an API error (toasts, inline notices). */
export function useProblemMessage(): (err: unknown) => string {
  const { t, i18n } = useTranslation();
  return (err) => t(`problem.${messageKey(err, i18n)}` as 'problem.generic');
}

const BUTTON =
  'touch-target relative inline-flex min-h-9 cursor-pointer items-center rounded-lg px-3 py-1.5 font-semibold text-sm shadow-xs outline-focus-ring focus-visible:outline-2 focus-visible:outline-offset-2';
const PRIMARY = `${BUTTON} bg-brand-solid text-black hover:bg-brand-solid_hover`;
const SECONDARY = `${BUTTON} bg-primary text-secondary ring-1 ring-primary ring-inset hover:bg-primary_hover`;

export interface ProblemAlertProps {
  error: unknown;
  onRetry?: () => void;
}

/**
 * Displays an API error. `step_up_required` opens the second factor dialog, then offers the
 * retry; `admin_mode_required` offers to enable admin mode. Technical details are never shown,
 * except the error of a document template, which its author has to fix.
 */
export function ProblemAlert({ error, onRetry }: ProblemAlertProps) {
  const { t, i18n } = useTranslation();
  const { me } = useSession();
  const [, setAdminMode] = useAdminMode();
  const stepUp = useStepUp();
  // The error the identity was confirmed for: a new refusal asks again.
  const [confirmedFor, setConfirmedFor] = useState<unknown>();
  const key = messageKey(error, i18n);

  async function confirmIdentity() {
    if (await stepUp()) setConfirmedFor(error);
  }

  if (key === 'step_up_required' && confirmedFor === error) return <StepUpDone onRetry={onRetry} />;

  return (
    <div
      role="alert"
      className="bg-error-primary ring-error_subtle flex flex-col gap-3 rounded-xl p-4 text-sm ring-1 @md:flex-row @md:items-start"
      data-ui
    >
      <AlertCircle className="text-fg-error-primary size-5 shrink-0" aria-hidden="true" />
      <div className="min-w-0 flex-1">
        <p className="text-error-primary font-medium">{t(`problem.${key}` as 'problem.generic')}</p>
        {key === 'template_invalid' && error instanceof ApiError && error.problem.detail && (
          <pre className="text-secondary mt-2 max-h-60 overflow-auto font-mono text-xs whitespace-pre-wrap">
            {error.problem.detail}
          </pre>
        )}
      </div>
      {(key === 'step_up_required' ||
        (key === 'admin_mode_required' && me.can_admin_mode) ||
        onRetry) && (
        <div className="flex flex-wrap gap-2">
          {key === 'step_up_required' && (
            <button
              type="button"
              className={PRIMARY}
              aria-haspopup="dialog"
              onClick={() => void confirmIdentity()}
            >
              {t('problem.stepUpAction')}
            </button>
          )}
          {key === 'admin_mode_required' && me.can_admin_mode && (
            <button type="button" className={SECONDARY} onClick={() => setAdminMode(true)}>
              {t('problem.adminModeAction')}
            </button>
          )}
          {onRetry && key !== 'step_up_required' && (
            <button type="button" className={SECONDARY} onClick={onRetry}>
              {t('common.retry')}
            </button>
          )}
        </div>
      )}
    </div>
  );
}

/** Shown once the identity is confirmed; focus moves to the retry button (or the message). */
function StepUpDone({ onRetry }: { onRetry?: () => void }) {
  const { t } = useTranslation();
  const retry = useRef<HTMLButtonElement>(null);
  const message = useRef<HTMLParagraphElement>(null);
  // Layout effect: runs before React Aria restores focus to the (removed) step-up button.
  useLayoutEffect(() => {
    (retry.current ?? message.current)?.focus();
  }, []);

  return (
    <div
      role="status"
      className="bg-success-primary ring-success_subtle flex flex-col gap-3 rounded-xl p-4 text-sm ring-1 @md:flex-row @md:items-start"
      data-ui
    >
      <CheckCircle className="text-fg-success-primary size-5 shrink-0" aria-hidden="true" />
      <p
        ref={message}
        tabIndex={-1}
        className="text-success-primary min-w-0 flex-1 font-medium outline-hidden"
      >
        {t('problem.stepUpDone')}
      </p>
      {onRetry && (
        <div className="flex flex-wrap gap-2">
          <button ref={retry} type="button" className={PRIMARY} onClick={onRetry}>
            {t('common.retry')}
          </button>
        </div>
      )}
    </div>
  );
}
