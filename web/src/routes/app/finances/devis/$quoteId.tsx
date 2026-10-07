import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { QuoteDetailPage } from '../../../../features/finance/QuoteDetailPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/finances/devis/$quoteId')({
  beforeLoad: guardAny([Permissions.quoteRead, Permissions.quoteCreate]),
  component: RouteComponent,
});

function RouteComponent() {
  const { quoteId } = Route.useParams();
  return <QuoteDetailPage key={quoteId} id={quoteId} />;
}
