import { createFileRoute } from '@tanstack/react-router';
import { useCallback } from 'react';
import { guard } from '../../../app/guard';
import { SheetCreatePage } from '../../../features/borrowing/SheetCreatePage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/borrowing/new')({
  beforeLoad: guard(Permissions.borrowingCreate),
  validateSearch: (search: Record<string, unknown>): { add?: string } => ({
    add: typeof search.add === 'string' && search.add ? search.add : undefined,
  }),
  component: CreateRoute,
});

function CreateRoute() {
  const { add } = Route.useSearch();
  const navigate = Route.useNavigate();
  const onAdded = useCallback(() => navigate({ search: {}, replace: true }), [navigate]);
  return <SheetCreatePage added={add} onAdded={onAdded} />;
}
