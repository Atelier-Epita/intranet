import { Button } from '@ui/base/buttons/button';
import { PenTool01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { submitSheet } from '../../api/borrowing';
import type { Sheet } from '../../api/borrowingTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { toast } from '../../components/toast';
import { serverFieldErrors } from '../../lib/forms';
import { PanelSection } from './PanelSection';
import { useSheetAction } from './useSheetAction';

/**
 * Sends the draft to its borrower for electronic signature (the sheet is rendered as a PDF).
 * `onItemsRequired` runs when the API refuses it because the sheet has no item.
 */
export function SignSubmit(props: { sheet: Sheet; onItemsRequired: () => void }) {
  const { sheet, onItemsRequired } = props;
  const { t } = useTranslation();
  const mutation = useSheetAction(
    sheet,
    () => submitSheet(sheet.id),
    () => toast.success(t('borrowing.sign.sent')),
  );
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
        onPress={() =>
          mutation.mutate(undefined, {
            onError: (err) => serverFieldErrors(err).item_ids && onItemsRequired(),
          })
        }
      >
        {t('borrowing.sign.submit')}
      </Button>
    </PanelSection>
  );
}
