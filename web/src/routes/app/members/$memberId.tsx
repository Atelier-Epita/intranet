import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import {
  MEMBER_TABS,
  MemberDetailPage,
  type MemberTab,
} from '../../../features/members/MemberDetailPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/members/$memberId')({
  beforeLoad: guard(Permissions.membersRead),
  validateSearch: (search: Record<string, unknown>): { tab?: MemberTab } => ({
    tab: MEMBER_TABS.find((tab) => tab === search.tab),
  }),
  component: MemberRoute,
});

function MemberRoute() {
  const { memberId } = Route.useParams();
  const { tab } = Route.useSearch();
  const navigate = Route.useNavigate();
  return (
    <MemberDetailPage
      memberId={memberId}
      tab={tab ?? 'profile'}
      onTab={(next) => navigate({ search: { tab: next }, replace: true })}
    />
  );
}
