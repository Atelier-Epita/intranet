import { Button } from '@ui/base/buttons/button';
import { useTranslation } from 'react-i18next';
import { ApiError } from '../../api/client';
import { useProblemMessage } from '../../app/ProblemAlert';

/**
 * An API error on the public order page. `ProblemAlert` itself needs a member session, which
 * the client referent does not have.
 */
export function ClientAlert({ error, onRetry }: { error: unknown; onRetry?: () => void }) {
  const { t } = useTranslation();
  const message = useProblemMessage();
  // An unknown, replaced, closed or expired link all answer 404: retrying cannot help.
  const gone = error instanceof ApiError && error.status === 404;
  return (
    <div
      role="alert"
      className="flex flex-col items-start gap-2 rounded-xl bg-error-primary p-4 text-sm ring-1 ring-error_subtle"
    >
      <p className="font-medium text-error-primary">
        {gone ? t('orders.client.gone') : message(error)}
      </p>
      {onRetry && !gone && (
        <Button size="sm" color="secondary" onPress={onRetry}>
          {t('common.retry')}
        </Button>
      )}
    </div>
  );
}
