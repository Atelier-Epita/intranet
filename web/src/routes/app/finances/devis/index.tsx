import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { QuotesPage } from '../../../../features/finance/QuotesPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/devis/')({
  beforeLoad: guardAny([Permissions.quoteRead, Permissions.quoteCreate]),
  component: () => <QuotesPage />,
});
