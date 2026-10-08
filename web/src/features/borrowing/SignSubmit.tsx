import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { type FormEvent, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { sheetArn, submitSheet } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { uploadFile } from '../../api/files';
import { ProblemAlert } from '../../app/ProblemAlert';
import { TextInput } from '../../components/form/fields';
import { SignaturePad } from '../../components/SignaturePad';
import { toast } from '../../components/toast';
import { clearBorrowingContext } from '../../lib/borrowingContext';
import { serverFieldErrors } from '../../lib/forms';
import { PanelSection } from './PanelSection';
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
      toast.success(t('borrowing.sign.done'));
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
    <PanelSection title={t('borrowing.sign.title')}>
      <form onSubmit={onSubmit} className="flex flex-col gap-4">
        <p className="text-sm">{t('borrowing.sign.lead', { count: sheet.lines.length })}</p>
        <TextInput
          label={t('borrowing.sign.signer')}
          isRequired
          maxLength={128}
          autoComplete="off"
          value={signer}
          onChange={setSigner}
        />
        <SignaturePad signerName={signer} onChange={setSignature} />
        {itemsError && (
          <p className="text-error-primary text-sm" role="alert">
            {t('borrowing.draft.itemsRequired')}
          </p>
        )}
        {mutation.isError && !itemsError && <ProblemAlert error={mutation.error} />}
        <Button
          type="submit"
          size="lg"
          className="max-sm:w-full sm:self-start"
          isDisabled={!signature || !signer.trim()}
          isLoading={mutation.isPending}
        >
          {t('borrowing.sign.submit')}
        </Button>
      </form>
    </PanelSection>
  );
}
