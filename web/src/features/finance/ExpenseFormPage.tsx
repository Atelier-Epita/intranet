import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { uploadFile } from '../../api/files';
import { financeArn } from '../../api/finance';
import { createExpense, moveExpense, updateExpense } from '../../api/financeOps';
import type { Expense, ExpenseInput } from '../../api/financeOpsTypes';
import { serverFieldErrors } from '../../lib/forms';
import { ExpenseForm, expenseValues } from './ExpenseForm';
import { financeKeys } from './queries';

/**
 * Saves a claim: creates or updates it, uploads the receipt photo (owner = the claim, so the
 * claim must exist first), attaches it, then submits it when asked.
 */
export async function saveExpense(
  existing: Expense | undefined,
  input: ExpenseInput,
  photo: File | null,
  submit: boolean,
): Promise<Expense> {
  let claim = existing ? await updateExpense(existing.id, input) : await createExpense(input);
  if (photo) {
    const stored = await uploadFile(photo, {
      owner: financeArn(claim.site_id, 'expense', claim.id),
      purpose: 'receipt',
    });
    claim = await updateExpense(claim.id, {
      ...input,
      receipt_file_ids: [...(claim.receipt_file_ids ?? []), stored.id],
    });
  }
  return submit ? moveExpense(claim.id, 'submit') : claim;
}

/** New expense claim, saved as a draft or submitted at once. */
export function ExpenseFormPage() {
  const { t, i18n } = useTranslation();
  const client = useQueryClient();
  const navigate = useNavigate();
  const [initial] = useState(() => expenseValues(undefined, i18n.language));
  const save = useMutation({
    mutationFn: (args: { input: ExpenseInput; photo: File | null; submit: boolean }) =>
      saveExpense(undefined, args.input, args.photo, args.submit),
    onSuccess: async (e) => {
      await client.invalidateQueries({ queryKey: financeKeys.list('expenses') });
      await navigate({
        to: '/app/finances/notes-de-frais/$expenseId',
        params: { expenseId: e.id },
      });
    },
  });
  return (
    <section aria-labelledby="expense-new-title">
      <p>
        <Link to="/app/finances/notes-de-frais">{t('finance.backToList')}</Link>
      </p>
      <h2 id="expense-new-title">{t('finance.expenses.new')}</h2>
      <ExpenseForm
        initial={initial}
        serverErrors={serverFieldErrors(save.error)}
        pending={save.isPending}
        error={save.error}
        onSubmit={(input, photo, submit) => save.mutate({ input, photo, submit })}
      />
    </section>
  );
}
