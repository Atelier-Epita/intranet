import { type QueryKey, useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { compact } from '../../lib/forms';
import { toast } from '../toast';
import { type FieldErrors, mergeFieldErrors } from './errors';

export interface FormSaveOptions<I, R> {
  /** Input to send, and the validation codes by field; nothing is sent while there are any. */
  validate: () => { input?: I; errors?: Partial<FieldErrors> };
  save: (input: I) => Promise<R>;
  /** Queries refreshed after a save. */
  invalidate?: readonly QueryKey[];
  /** Toast text (default "saved"); `null` shows none. */
  success?: string | null | ((result: R) => string);
  /** Usually closes the form. */
  onSaved?: (result: R) => void;
}

/**
 * Submission of a `FormModal`: validates, saves, refreshes the lists, toasts, then calls
 * `onSaved`. Spread `modal` on the `FormModal` and pass `errors.<field>` to the fields.
 */
export function useFormSave<I, R>(options: FormSaveOptions<I, R>) {
  const { validate, save, invalidate = [], success, onSaved } = options;
  const { t } = useTranslation();
  const client = useQueryClient();
  const [errors, setErrors] = useState<FieldErrors>({});
  const mutation = useMutation({
    mutationFn: save,
    onSuccess: async (result) => {
      // Awaited: a form reopened at once must not start from the values before the save.
      await Promise.all(invalidate.map((queryKey) => client.invalidateQueries({ queryKey })));
      const text = typeof success === 'function' ? success(result) : success;
      if (text !== null) toast.success(text ?? t('common.saved'));
      onSaved?.(result);
    },
  });

  /** Validates and shows the field errors; returns the input when there are none. */
  function check(): I | undefined {
    const { input, errors: codes = {} } = validate();
    const found = compact(codes) as FieldErrors;
    setErrors(found);
    return Object.keys(found).length === 0 ? input : undefined;
  }

  function onSubmit() {
    const input = check();
    if (input !== undefined) mutation.mutate(input);
  }

  return {
    check,
    errors: mergeFieldErrors(errors, mutation.error),
    modal: { onSubmit, isSubmitting: mutation.isPending, error: mutation.error },
  };
}
