import { createFileRoute, redirect } from '@tanstack/react-router';

const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);

/**
 * `BANK_REDIRECT_URL` of bank-sync. The real handler lives under /app (login enforced, and the
 * gateway only redirects back to /app paths after login): forward with the query preserved.
 */
export const Route = createFileRoute('/finance/bank/callback')({
  validateSearch: (search: Record<string, unknown>) => ({
    code: str(search.code),
    state: str(search.state),
    error: str(search.error),
  }),
  beforeLoad: ({ search }) => {
    throw redirect({ to: '/app/finances/banque/retour', search, replace: true });
  },
});
