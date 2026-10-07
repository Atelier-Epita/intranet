import { useMutation, useQueryClient } from '@tanstack/react-query';
import { type FormEvent, useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { sheetArn, submitSheet } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { uploadFile } from '../../api/files';
import { ProblemAlert } from '../../app/ProblemAlert';
import { SignaturePad } from '../../components/SignaturePad';
import { clearBorrowingContext } from '../../lib/borrowingContext';
import { serverFieldErrors } from '../../lib/forms';
import { borrowingKeys } from './queries';

export interface SignSubmitProps {
  sheet: Sheet;
  /** Called when the API refuses the submission because the sheet has no item. */
  onItemsRequired?: () => void;
}

/** Borrower signature (stored as an SVG file of the sheet) and submission for approval. */
export function SignSubmit({ sheet, onItemsRequired }: SignSubmitProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const id = useId();
  const [signer, setSigner] = useState(sheet.borrower.display_name);
  const [signature, setSignature] = useState<File | null>(null);
  const mutation = useMutation({
    mutationFn: async () => {
      const stored = await uploadFile(signature as File, {
        owner: sheetArn(sheet),
        purpose: 'signature',
      });
      return submitSheet(sheet.id, stored.id, signer.trim());
    },
    onSuccess: (next) => {
      clearBorrowingContext();
      client.setQueryData(borrowingKeys.sheet(sheet.id), next);
      void client.invalidateQueries({ queryKey: borrowingKeys.lists() });
    },
    onError: (err) => {
      if (serverFieldErrors(err).item_ids) onItemsRequired?.();
    },
  });
  const itemsError = mutation.isError && Boolean(serverFieldErrors(mutation.error).item_ids);

  function onSubmit(e: FormEvent) {
    e.preventDefault();
    if (signature && signer.trim()) mutation.mutate();
  }

  return (
    <form className="section" onSubmit={onSubmit} aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`}>{t('borrowing.sign.title')}</h2>
      <p>{t('borrowing.sign.lead', { count: sheet.lines.length })}</p>
      <div className="field">
        <label htmlFor={`${id}-signer`}>{t('borrowing.sign.signer')}</label>
        <input
          id={`${id}-signer`}
          className="input"
          required
          maxLength={128}
          autoComplete="off"
          value={signer}
          onChange={(e) => setSigner(e.target.value)}
        />
      </div>
      <SignaturePad signerName={signer} onChange={setSignature} />
      {itemsError && (
        <p className="field-error" role="alert">
          {t('borrowing.draft.itemsRequired')}
        </p>
      )}
      {mutation.isError && !itemsError && <ProblemAlert error={mutation.error} />}
      <button
        type="submit"
        className="button button-primary"
        disabled={!signature || !signer.trim() || mutation.isPending}
      >
        {t('borrowing.sign.submit')}
      </button>
    </form>
  );
}
