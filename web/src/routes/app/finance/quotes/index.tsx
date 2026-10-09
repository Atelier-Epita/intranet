import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { parseFinanceSearch } from '../../../../features/finance/overlays';
import { QuotesPage } from '../../../../features/finance/QuotesPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/quotes/')({
  beforeLoad: guardAny([Permissions.quoteRead, Permissions.quoteCreate]),
  validateSearch: parseFinanceSearch,
  component: () => <QuotesPage />,
});
