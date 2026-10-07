import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { BankPage } from '../../../../features/finance/BankPage';
import { Permissions } from '../../../../lib/permissions';

const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);

export const Route = createFileRoute('/app/finances/banque/')({
  beforeLoad: guardAny([Permissions.accountRead, Permissions.accountManage]),
  validateSearch: (
    search: Record<string, unknown>,
  ): { consent?: 'ok' | 'error'; reason?: string } => ({
    consent: search.consent === 'ok' || search.consent === 'error' ? search.consent : undefined,
    reason: str(search.reason),
  }),
  component: BankRoute,
});

function BankRoute() {
  const { consent, reason } = Route.useSearch();
  return <BankPage consent={consent} reason={reason} />;
}
