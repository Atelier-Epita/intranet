import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { MembersPage } from '../../../features/members/MembersPage';
import { parseMembersSearch } from '../../../features/members/overlays';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/members/')({
  beforeLoad: guard(Permissions.membersRead),
  validateSearch: parseMembersSearch,
  component: MembersPage,
});
