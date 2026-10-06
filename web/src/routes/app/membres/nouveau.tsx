import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../app/guard';
import { MemberCreatePage } from '../../../features/members/MemberCreatePage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/membres/nouveau')({
  beforeLoad: guard(Permissions.membersCreate),
  component: MemberCreatePage,
});
