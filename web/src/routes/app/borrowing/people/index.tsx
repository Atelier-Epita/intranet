import { createFileRoute } from '@tanstack/react-router';
import { guard } from '../../../../app/guard';
import { PersonsPage } from '../../../../features/borrowing/PersonsPage';
import { memberHead } from '../../../../lib/head';
import { Permissions } from '../../../../lib/permissions';
import { searchText } from '../../../../lib/searchText';

export const Route = createFileRoute('/app/borrowing/people/')({
  head: memberHead('borrowing.persons.title'),
  beforeLoad: guard(Permissions.personManage),
  validateSearch: (
    search: Record<string, unknown>,
  ): { modal?: string; panel?: string; id?: string } => ({
    modal: searchText(search.modal),
    panel: searchText(search.panel),
    id: searchText(search.id),
  }),
  component: PersonsPage,
});
