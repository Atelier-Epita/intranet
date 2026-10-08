import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { getItem } from '../../api/inventory';
import { listDirectory } from '../../api/members';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { inventoryKeys } from '../inventory/queries';
import { memberKeys } from '../members/queries';
import { useDirectoryRoles } from './queries';

const LABEL_STALE = 5 * 60_000;

/** Display name of a member (public directory), falling back to the ID. */
export function MemberName({ id }: { id: string }) {
  const { me } = useSession();
  const query = useQuery({
    queryKey: [...memberKeys.all, 'directory', id],
    queryFn: ({ signal }) => listDirectory({ ids: [id], limit: 1 }, signal),
    enabled: id !== me.id,
    select: (page) => page.items[0],
    staleTime: LABEL_STALE,
    retry: false,
  });
  if (id === me.id) return <span>{me.display_name}</span>;
  return query.data ? <span>{query.data.display_name}</span> : <code>{id}</code>;
}

/** Name of a global role, or of a role of `projectId`, falling back to the ID. */
export function RoleName({ id, projectId }: { id: string; projectId?: string }) {
  const roles = useDirectoryRoles(projectId);
  const name = roles.data?.find((r) => r.id === id)?.name;
  return <>{name ?? <code>{id}</code>}</>;
}

/** Inventory item name with a link to it when readable, falling back to the ID. */
export function ItemName({ id }: { id: string }) {
  const { can } = useSession();
  const readable = can(Permissions.inventoryRead);
  const query = useQuery({
    queryKey: inventoryKeys.item(id),
    queryFn: ({ signal }) => getItem(id, signal),
    enabled: readable,
    staleTime: LABEL_STALE,
    retry: false,
  });
  const item = query.data;
  if (!item) return <code>{id}</code>;
  return (
    <Link
      to="/app/inventory/$itemId"
      params={{ itemId: id }}
      className="font-medium text-brand-secondary underline-offset-4 hover:underline"
    >
      {item.name} <code className="text-tertiary text-xs">{item.short_code}</code>
    </Link>
  );
}
