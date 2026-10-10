import { createFileRoute, redirect } from '@tanstack/react-router';
import { MEMBER_TABS } from '../../../features/members/overlays';

/** Legacy member page: redirects to the member slide-out of the list (search results link here). */
export const Route = createFileRoute('/app/members/$memberId')({
  beforeLoad: ({ params, search }) => {
    const tab = MEMBER_TABS.find((t) => t === (search as { tab?: unknown }).tab);
    throw redirect({
      to: '/app/members',
      search: { panel: 'member', id: params.memberId, tab },
      replace: true,
    });
  },
});
