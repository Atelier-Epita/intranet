import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../app/guard';
import { FINANCE_PERMISSIONS } from '../../features/finance/access';
import { FinanceLayout } from '../../features/finance/FinanceLayout';

export const Route = createFileRoute('/app/finances')({
  beforeLoad: guardAny(FINANCE_PERMISSIONS),
  component: FinanceLayout,
});
