import { createFileRoute } from '@tanstack/react-router';
import { guardWhen } from '../../../app/guard';
import { paymentAccess } from '../../../features/finance/access';
import { parseFinanceSearch } from '../../../features/finance/overlays';
import { PaymentsPage } from '../../../features/finance/PaymentsPage';

export const Route = createFileRoute('/app/finance/payments')({
  beforeLoad: guardWhen((can) => paymentAccess(can).read),
  validateSearch: parseFinanceSearch,
  component: () => <PaymentsPage />,
});
