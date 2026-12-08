import { createFileRoute } from '@tanstack/react-router';
import { ClientForm } from '../../features/orders/ClientForm';
import { PUBLIC_WRAP } from '../../layouts/publicStyles';

export const Route = createFileRoute('/_public/commande')({
  head: () => ({ meta: [{ name: 'robots', content: 'noindex' }] }),
  component: () => (
    <div className={`${PUBLIC_WRAP} py-8`} data-ui>
      <ClientForm />
    </div>
  ),
});
