import { useTranslation } from 'react-i18next';
import type { Sheet } from '../../api/borrowingTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { PanelSection } from './PanelSection';
import { SheetLines, SheetSummary } from './SheetSummary';

/** Last step of a draft: what the borrower is about to sign. */
export function SignStep({ sheet, error }: { sheet: Sheet; error: unknown }) {
  const { t } = useTranslation();
  return (
    <>
      <SheetSummary sheet={sheet} />
      <SheetLines sheet={sheet} />
      <PanelSection title={t('borrowing.sign.title')}>
        <p className="max-w-prose text-sm">
          {t('borrowing.sign.lead', { count: sheet.lines.length })}
        </p>
        {error ? <ProblemAlert error={error} /> : null}
      </PanelSection>
    </>
  );
}
