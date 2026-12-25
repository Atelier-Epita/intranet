import { useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { useEffect, useRef } from 'react';
import { useTranslation } from 'react-i18next';
import { completeConnection, connectionIdFromState } from '../../api/bank';
import { ApiError } from '../../api/client';
import { bankKeys } from './queries';

export interface BankCallbackParams {
  code?: string;
  state?: string;
  error?: string;
}

/**
 * Completes a bank consent: reads the connection ID from `state` (`<connection id>.<random>`),
 * forwards code / state / error to bank-sync, then returns to the bank page with the outcome.
 */
export async function completeConsent(
  params: BankCallbackParams,
): Promise<{ consent: 'ok' | 'error'; reason?: string }> {
  const id = params.state ? connectionIdFromState(params.state) : undefined;
  if (!params.state || !id) return { consent: 'error', reason: 'authorisation_failed' };
  try {
    await completeConnection(id, { code: params.code, state: params.state, error: params.error });
    if (params.error) return { consent: 'error', reason: 'consent_rejected' };
    return { consent: 'ok' };
  } catch (err) {
    return { consent: 'error', reason: err instanceof ApiError ? err.code : undefined };
  }
}

/** Landing page of the bank consent redirect. */
export function BankCallbackPage({ params }: { params: BankCallbackParams }) {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const started = useRef(false);
  useEffect(() => {
    // The code is single-use: never send it twice (React strict mode runs effects twice).
    if (started.current) return;
    started.current = true;
    void completeConsent(params).then(async (search) => {
      await queryClient.invalidateQueries({ queryKey: bankKeys.all });
      await navigate({ to: '/app/finance/bank', search, replace: true });
    });
  }, [params, navigate, queryClient]);
  return (
    <p role="status" aria-live="polite" className="text-md text-tertiary py-12 text-center" data-ui>
      {t('finance.bank.completing')}
    </p>
  );
}
