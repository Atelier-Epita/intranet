import { useTranslation } from 'react-i18next';
import { stepUpUrl } from '../api/auth';
import { ApiError } from '../api/client';
import { useSession } from './SessionContext';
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
  return 'generic';
}

function currentPath(): string {
  return `${window.location.pathname}${window.location.search}`;
}

export interface ProblemAlertProps {
  error: unknown;
  onRetry?: () => void;
}

/**
 * Displays an API error. `step_up_required` offers a passkey validation and
 * `admin_mode_required` offers to enable admin mode; technical details are never shown.
 */
export function ProblemAlert({ error, onRetry }: ProblemAlertProps) {
  const { t } = useTranslation();
  const { me } = useSession();
  const [, setAdminMode] = useAdminMode();
  const key = messageKey(error);

  return (
    <div role="alert" className="alert">
      <p>{t(`problem.${key}` as 'problem.generic')}</p>
      <div className="actions">
        {key === 'step_up_required' && (
          <a className="button button-primary" href={stepUpUrl(currentPath())}>
            {t('problem.stepUpAction')}
          </a>
        )}
        {key === 'admin_mode_required' && me.can_admin_mode && (
          <button type="button" className="button" onClick={() => setAdminMode(true)}>
            {t('problem.adminModeAction')}
          </button>
        )}
        {onRetry && key !== 'step_up_required' && (
          <button type="button" className="button" onClick={onRetry}>
            {t('common.retry')}
          </button>
        )}
      </div>
    </div>
  );
}
