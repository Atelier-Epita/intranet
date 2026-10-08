import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { PersonsPage } from '../../../../features/borrowing/PersonsPage';
import { Permissions } from '../../../../lib/permissions';

const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);

export const Route = createFileRoute('/app/borrowing/people/')({
  beforeLoad: guard(Permissions.personManage),
  validateSearch: (
    search: Record<string, unknown>,
  ): { modal?: string; panel?: string; id?: string } => ({
    modal: str(search.modal),
    panel: str(search.panel),
    id: str(search.id),
  }),
  component: PersonsPage,
});
