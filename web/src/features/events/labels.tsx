import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { getRole } from '../../api/authz';
import { getItem } from '../../api/inventory';
import { getMember } from '../../api/members';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';
import { inventoryKeys } from '../inventory/queries';
import { memberKeys } from '../members/queries';

const LABEL_STALE = 5 * 60_000;

/** Display name of a member, falling back to the ID when it cannot be read. */
export function MemberName({ id }: { id: string }) {
  const { can, me } = useSession();
  const query = useQuery({
    queryKey: memberKeys.detail(id),
    queryFn: ({ signal }) => getMember(id, false, signal),
    enabled: can(Permissions.membersRead) && id !== me.id,
    staleTime: LABEL_STALE,
    retry: false,
  });
  if (id === me.id) return <span>{me.display_name}</span>;
  const m = query.data;
  return m ? <span>{m.display_name || `${m.first_name} ${m.last_name}`}</span> : <code>{id}</code>;
}

/** Name of a role (global or project), falling back to the ID. */
export function RoleName({ id }: { id: string }) {
  const { can } = useSession();
  const query = useQuery({
    queryKey: ['authz', 'roles', 'detail', id],
    queryFn: ({ signal }) => getRole(id, signal),
    enabled: can(Permissions.rolesRead),
    staleTime: LABEL_STALE,
    retry: false,
  });
  return <>{query.data?.name ?? <code>{id}</code>}</>;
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
    <Link to="/app/inventaire/$itemId" params={{ itemId: id }}>
      {item.name} <code className="muted">{item.short_code}</code>
    </Link>
  );
}
