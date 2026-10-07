import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { QuoteEditorPage } from '../../../../features/finance/QuoteEditorPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/devis/nouveau')({
  beforeLoad: guard(Permissions.quoteCreate),
  component: () => <QuoteEditorPage />,
});
