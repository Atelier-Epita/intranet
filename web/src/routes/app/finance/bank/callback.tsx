import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import {
  BankCallbackPage,
  type BankCallbackParams,
} from '../../../../features/finance/BankCallbackPage';
import { memberHead } from '../../../../lib/head';
import { Permissions } from '../../../../lib/permissions';
import { searchText } from '../../../../lib/searchText';

/** Consent return of the bank (forwarded from `/finance/bank/callback`, login enforced). */
export const Route = createFileRoute('/app/finance/bank/callback')({
  head: memberHead('finance.sections.bank'),
  beforeLoad: guard(Permissions.accountManage),
  validateSearch: (search: Record<string, unknown>): BankCallbackParams => ({
    code: searchText(search.code),
    state: searchText(search.state),
    error: searchText(search.error),
  }),
  component: CallbackRoute,
});

function CallbackRoute() {
  const params = Route.useSearch();
  return <BankCallbackPage params={params} />;
}
