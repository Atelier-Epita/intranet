import { createFileRoute } from '@tanstack/react-router';
import { useCallback } from 'react';
import { guard } from '../../../app/guard';
import { SheetCreatePage } from '../../../features/borrowing/SheetCreatePage';
import { Permissions } from '../../../lib/permissions';

export const Route = createFileRoute('/app/emprunts/nouveau')({
  beforeLoad: guard(Permissions.borrowingCreate),
  validateSearch: (search: Record<string, unknown>): { ajout?: string } => ({
    ajout: typeof search.ajout === 'string' && search.ajout ? search.ajout : undefined,
  }),
  component: CreateRoute,
});

function CreateRoute() {
  const { ajout } = Route.useSearch();
  const navigate = Route.useNavigate();
  const onAdded = useCallback(() => navigate({ search: {}, replace: true }), [navigate]);
  return <SheetCreatePage added={ajout} onAdded={onAdded} />;
}
