import type { Item } from '../../api/inventoryTypes';
import { useSession } from '../../app/SessionContext';
import { Permissions } from '../../lib/permissions';

/** The item is free and the user may borrow it. */
export function useCanBorrow(item: Item): boolean {
  const { can } = useSession();
  return item.status === 'available' && !item.custody?.sheet_id && can(Permissions.borrowingCreate);
}

/** Loan form with the item already selected. */
export const borrowHref = (item: Item) =>
  `/app/borrowing?modal=sheet-new&add=${encodeURIComponent(item.id)}`;
