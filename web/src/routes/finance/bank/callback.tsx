import { createFileRoute, redirect } from '@tanstack/react-router';
import { searchText } from '../../../lib/searchText';

/**
 * `BANK_REDIRECT_URL` of bank-sync. The real handler lives under /app (login enforced, and the
 * gateway only redirects back to /app paths after login): forward with the query preserved.
 */
export const Route = createFileRoute('/finance/bank/callback')({
  validateSearch: (search: Record<string, unknown>) => ({
    code: searchText(search.code),
    state: searchText(search.state),
    error: searchText(search.error),
  }),
  beforeLoad: ({ search }) => {
    throw redirect({ to: '/app/finance/bank/callback', search, replace: true });
  },
});
