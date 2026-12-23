import { createFileRoute, redirect } from '@tanstack/react-router';
import { oldProductionLink } from '../../features/projects/production/oldLink';

/** Former production page of the sales: the production is in the projects. */
export const Route = createFileRoute('/app/sales_/production')({
  beforeLoad: async ({ search }) => {
    throw redirect({ href: await oldProductionLink(search), replace: true });
  },
});
