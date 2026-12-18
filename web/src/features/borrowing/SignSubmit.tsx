import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { PenTool01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { submitSheet } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { toast } from '../../components/toast';
import { serverFieldErrors } from '../../lib/forms';
import { PanelSection } from './PanelSection';
import { borrowingKeys } from './queries';

export interface SignSubmitProps {
  sheet: Sheet;
  /** Called when the API refuses the submission because the sheet has no item. */
  onItemsRequired?: () => void;
}

/** Sends the draft to its borrower for electronic signature (the sheet is rendered as a PDF). */
export function SignSubmit({ sheet, onItemsRequired }: SignSubmitProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const mutation = useMutation({
    mutationFn: () => submitSheet(sheet.id),
    onSuccess: (next) => {
      client.setQueryData(borrowingKeys.sheet(sheet.id), next);
      void client.invalidateQueries({ queryKey: borrowingKeys.lists() });
      toast.success(t('borrowing.sign.sent'));
    },
    onError: (err) => {
      if (serverFieldErrors(err).item_ids) onItemsRequired?.();
    },
  });
  const itemsError = mutation.isError && Boolean(serverFieldErrors(mutation.error).item_ids);

  return (
    <PanelSection title={t('borrowing.sign.title')}>
      <p className="text-sm">{t('borrowing.sign.lead', { count: sheet.lines.length })}</p>
      {itemsError && (
        <p className="text-error-primary text-sm" role="alert">
          {t('borrowing.draft.itemsRequired')}
        </p>
      )}
      {mutation.isError && !itemsError && <ProblemAlert error={mutation.error} />}
      <Button
        size="lg"
        iconLeading={PenTool01}
        className="max-sm:w-full sm:self-start"
        isLoading={mutation.isPending}
        onPress={() => mutation.mutate()}
      >
        {t('borrowing.sign.submit')}
      </Button>
    </PanelSection>
  );
}
