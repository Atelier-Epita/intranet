import { useTranslation } from 'react-i18next';
import { serverFieldErrors } from '../../lib/forms';

/** Field → validation code map (`required`, `email`, `too_long`…), client or server side. */
export type FieldErrors = Record<string, string>;

/**
 * Merges client-side validation codes with the `fields` of a 422 problem returned by the API
 * (server codes win: they reflect the stored state).
 */
export function mergeFieldErrors(client: FieldErrors, serverError: unknown): FieldErrors {
  return { ...client, ...serverFieldErrors(serverError) };
}

/** Translates a validation code through `validation.<code>` (generic message as fallback). */
export function useErrorMessage(): (code: string | undefined) => string | undefined {
  const { t } = useTranslation();
  return (code) =>
    code
      ? t(`validation.${code}` as 'validation.invalid', { defaultValue: t('validation.invalid') })
      : undefined;
}
