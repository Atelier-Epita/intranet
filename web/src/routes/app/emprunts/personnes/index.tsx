import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { PersonsPage } from '../../../../features/borrowing/PersonsPage';
import { Permissions } from '../../../../lib/permissions';

export const Route = createFileRoute('/app/emprunts/personnes/')({
  beforeLoad: guard(Permissions.personManage),
  component: PersonsPage,
});
