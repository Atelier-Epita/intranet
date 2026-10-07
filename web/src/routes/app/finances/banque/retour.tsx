import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import {
  BankCallbackPage,
  type BankCallbackParams,
} from '../../../../features/finance/BankCallbackPage';
import { Permissions } from '../../../../lib/permissions';

const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);

/** Consent return of the bank (forwarded from `/finance/bank/callback`, login enforced). */
export const Route = createFileRoute('/app/finances/banque/retour')({
  beforeLoad: guard(Permissions.accountManage),
  validateSearch: (search: Record<string, unknown>): BankCallbackParams => ({
    code: str(search.code),
    state: str(search.state),
    error: str(search.error),
  }),
  component: CallbackRoute,
});

function CallbackRoute() {
  const params = Route.useSearch();
  return <BankCallbackPage params={params} />;
}
