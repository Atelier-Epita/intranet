import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { parseFinanceSearch } from '../../../../features/finance/overlays';
import { QuotesPage } from '../../../../features/finance/QuotesPage';
import { memberHead } from '../../../../lib/head';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finance/quotes/')({
  head: memberHead('finance.sections.quotes'),
  beforeLoad: guardAny([Permissions.quoteRead, Permissions.quoteCreate]),
  validateSearch: parseFinanceSearch,
  component: () => <QuotesPage />,
});
