import { AlertCircle, CheckCircle } from '@untitledui/icons';
import { useLayoutEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../api/client';
import { useSession } from './SessionContext';
import { useStepUp } from './stepUp';
import { useAdminMode } from './useAdminMode';

const KNOWN = new Set([
  'step_up_required',
  'admin_mode_required',
  'forbidden',
  'not_found',
  'network_error',
  'conflict',
  'concurrent_modification',
  'status_in_use',
  'system_role',
  'rate_limited',
  'validation_failed',
  'audit_verification_failed',
  'status_exists',
  'role_name_taken',
  'member_deleted',
  'member_erased',
  'member_not_deleted',
  'member_not_found',
  'workspace_email_unavailable',
  'payload_too_large',
  'unsupported_media_type',
  'item_deleted',
  'item_not_deleted',
  'item_not_found',
  'label_too_small',
  'project_exists',
  'project_rejected',
  'use_failure_report',
  'item_inactive',
  'item_has_tasks',
  'not_grouped',
  'no_project',
  'task_not_found',
  'too_many_units',
  'too_many_items',
  'items_unavailable',
  'insufficient_stock',
  'not_consumable',
  'location_exists',
  'location_not_empty',
  'location_not_found',
  'location_type_exists',
  'location_type_in_use',
  'parent_not_found',
  'too_deep',
  'version_mismatch',
  'version_conflict',
  'export_too_large',
  'invalid_csv',
  'sheet_not_draft',
  'sheet_not_pending',
  'sheet_not_active',
  'sheet_not_cancellable',
  'sheet_not_editable',
  'sheet_not_detectable',
  'sheet_not_found',
  'identity_photo_required',
  'person_not_found',
  'person_shredded',
  'photo_not_found',
  'not_allowed',
  'service_unavailable',
  // Finance and bank-sync.
  'invalid_transition',
  'allocation_mismatch',
  'transaction_not_open',
  'invoice_issued',
  'invoice_not_issued',
  'credit_exceeds_invoice',
  'not_creditable',
  'overpayment',
  'seller_incomplete',
  'quote_not_draft',
  'quote_not_accepted',
  'quote_converted',
  'purchase_locked',
  'expense_locked',
  'self_approval',
  'sync_in_progress',
  'provider_disabled',
  'credentials_rejected',
  'consent_rejected',
  'consent_expired',
  'authorisation_failed',
  'not_active',
  'not_pending',
  // Sales catalogue.
  'product_exists',
  'product_not_found',
  'product_in_bundle',
  'category_exists',
  'category_in_use',
  'category_not_found',
  'schema_breaks_products',
  'too_many_assets',
  'asset_not_found',
  // Sales promotions and orders.
  'promotion_exists',
  'promotion_not_found',
  'order_not_found',
  'order_locked',
  'order_not_draft',
  'order_has_documents',
  'order_not_confirmed',
  'document_pending',
  'nothing_to_invoice',
  'deposit_after_invoice',
  'line_not_found',
  'line_not_customer_supplied',
  'finance_rejected',
  'finance_not_found',
  // Second factors.
  'mfa_invalid',
  'mfa_locked',
  'mfa_not_enrolled',
  'mfa_factor_limit',
  'mfa_factor_not_found',
  'mfa_factor_exists',
  'mfa_factor_confirmed',
  'mfa_challenge_not_found',
  'authz_unavailable',
  'session_unavailable',
  // Discord.
  'discord_error',
  'discord_forbidden',
]);

function messageKey(err: unknown): string {
  if (!(err instanceof ApiError)) return 'generic';
  const code = err.code ?? '';
  if (KNOWN.has(code)) return code;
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
  const { t } = useTranslation();
  return (err) => t(`problem.${messageKey(err)}` as 'problem.generic');
}

const BUTTON =
  'inline-flex min-h-9 cursor-pointer items-center rounded-lg px-3 py-1.5 font-semibold text-sm shadow-xs outline-focus-ring focus-visible:outline-2 focus-visible:outline-offset-2';
const PRIMARY = `${BUTTON} bg-brand-solid text-black hover:bg-brand-solid_hover`;
const SECONDARY = `${BUTTON} bg-primary text-secondary ring-1 ring-primary ring-inset hover:bg-primary_hover`;

export interface ProblemAlertProps {
  error: unknown;
  onRetry?: () => void;
}

/**
 * Displays an API error. `step_up_required` opens the second factor dialog, then offers the
 * retry; `admin_mode_required` offers to enable admin mode; technical details are never shown.
 */
export function ProblemAlert({ error, onRetry }: ProblemAlertProps) {
  const { t } = useTranslation();
  const { me } = useSession();
  const [, setAdminMode] = useAdminMode();
  const stepUp = useStepUp();
  // The error the identity was confirmed for: a new refusal asks again.
  const [confirmedFor, setConfirmedFor] = useState<unknown>();
  const key = messageKey(error);

  async function confirmIdentity() {
    if (await stepUp()) setConfirmedFor(error);
  }

  if (key === 'step_up_required' && confirmedFor === error) return <StepUpDone onRetry={onRetry} />;

  return (
    <div
      role="alert"
      className="flex flex-col gap-3 rounded-xl bg-error-primary p-4 text-sm ring-1 ring-error_subtle sm:flex-row sm:items-start"
      data-ui
    >
      <AlertCircle className="size-5 shrink-0 text-fg-error-primary" aria-hidden="true" />
      <p className="min-w-0 flex-1 font-medium text-error-primary">
        {t(`problem.${key}` as 'problem.generic')}
      </p>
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
      className="flex flex-col gap-3 rounded-xl bg-success-primary p-4 text-sm ring-1 ring-success_subtle sm:flex-row sm:items-start"
      data-ui
    >
      <CheckCircle className="size-5 shrink-0 text-fg-success-primary" aria-hidden="true" />
      <p
        ref={message}
        tabIndex={-1}
        className="min-w-0 flex-1 font-medium text-success-primary outline-hidden"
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
