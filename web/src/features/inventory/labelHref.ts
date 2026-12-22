import { resolveCode } from '../../api/inventory';
import { getLocationByCode } from '../../api/inventoryOps';
import { getItemByCode } from '../../api/salesProduction';
import { getBorrowingContext, withAddedItem } from '../../lib/borrowingContext';
import { InventoryOverlays } from './queries';

/**
 * Page of a label short code, told apart by its letter: `L-` a location, `P-` a production item,
 * else an inventory item, handed to the ongoing borrowing action of this tab if there is one.
 */
export async function labelHref(code: string, signal?: AbortSignal): Promise<string> {
  if (/^l-?[a-z0-9]{8}$/i.test(code)) {
    const { id } = await getLocationByCode(code, signal);
    return `/app/inventory?panel=${InventoryOverlays.location}&id=${encodeURIComponent(id)}`;
  }
  if (/^p-/i.test(code)) {
    const { id } = await getItemByCode(code, signal);
    return `/app/sales/production?panel=item&id=${encodeURIComponent(id)}`;
  }
  const { id } = await resolveCode(code, signal);
  const context = getBorrowingContext();
  if (context) return withAddedItem(context, id);
  return `/app/inventory?panel=${InventoryOverlays.item}&id=${encodeURIComponent(id)}`;
}
