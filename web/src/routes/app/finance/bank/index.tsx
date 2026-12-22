import { createFileRoute } from '@tanstack/react-router';
import { guardAny } from '../../../../app/guard';
import { BankPage } from '../../../../features/finance/BankPage';
import { type FinanceSearch, parseFinanceSearch } from '../../../../features/finance/overlays';
import { memberHead } from '../../../../lib/head';
import { Permissions } from '../../../../lib/permissions';
import { searchText } from '../../../../lib/searchText';

export const Route = createFileRoute('/app/finance/bank/')({
  head: memberHead('finance.sections.bank'),
  beforeLoad: guardAny([Permissions.accountRead, Permissions.accountManage]),
  validateSearch: (
    search: Record<string, unknown>,
  ): FinanceSearch & { consent?: 'ok' | 'error'; reason?: string } => ({
    ...parseFinanceSearch(search),
    consent: search.consent === 'ok' || search.consent === 'error' ? search.consent : undefined,
    reason: searchText(search.reason),
  }),
  component: BankRoute,
});

function BankRoute() {
  const { consent, reason } = Route.useSearch();
  return <BankPage consent={consent} reason={reason} />;
}
