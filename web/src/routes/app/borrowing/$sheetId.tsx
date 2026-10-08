import { createFileRoute } from '@tanstack/react-router';
import { useCallback } from 'react';
import { guardAny } from '../../../app/guard';
import { SheetDetailPage } from '../../../features/borrowing/SheetDetailPage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/borrowing/$sheetId')({
  beforeLoad: guardAny([
    Permissions.borrowingRead,
    Permissions.borrowingCreate,
    Permissions.borrowingApprove,
  ]),
  validateSearch: (search: Record<string, unknown>): { add?: string } => ({
    add: typeof search.add === 'string' && search.add ? search.add : undefined,
  }),
  component: SheetRoute,
});

function SheetRoute() {
  const { sheetId } = Route.useParams();
  const { add } = Route.useSearch();
  const navigate = Route.useNavigate();
  const onAdded = useCallback(() => navigate({ search: {}, replace: true }), [navigate]);
  return <SheetDetailPage key={sheetId} sheetId={sheetId} added={add} onAdded={onAdded} />;
}
