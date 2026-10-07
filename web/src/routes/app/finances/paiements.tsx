import { createFileRoute } from '@tanstack/react-router';
import { guardWhen } from '../../../app/guard';
import { paymentAccess } from '../../../features/finance/access';
import { PaymentsPage } from '../../../features/finance/PaymentsPage';

export const Route = createFileRoute('/app/finances/paiements')({
  beforeLoad: guardWhen((can) => paymentAccess(can).read),
  component: () => <PaymentsPage />,
});
