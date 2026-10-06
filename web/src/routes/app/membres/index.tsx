import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { MembersPage } from '../../../features/members/MembersPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/membres/')({
  beforeLoad: guard(Permissions.membersRead),
  component: MembersPage,
});
