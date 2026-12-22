import { resolveCode } from '../../api/inventory';
import { getLocationByCode } from '../../api/inventoryOps';
import { getItemByCode } from '../../api/salesProduction';
import { getBorrowingContext, withAddedItem } from '../../lib/borrowingContext';
import { InventoryOverlays } from './queries';

/** What a label identifies and the page opening it. */
export interface LabelTarget {
  /** `loan`: an item, handed to the ongoing borrowing action of this tab. */
  kind: 'item' | 'loan' | 'location' | 'production';
  name: string;
  href: string;
}

/**
 * Looks up a label short code, told apart by its letter: `L-` a location, `P-` a production item,
 * else an inventory item, for the ongoing borrowing action of this tab if there is one.
 */
export async function labelTarget(code: string, signal?: AbortSignal): Promise<LabelTarget> {
  if (/^l-?[a-z0-9]{8}$/i.test(code)) {
    const { id, name } = await getLocationByCode(code, signal);
    const href = `/app/inventory?panel=${InventoryOverlays.location}&id=${encodeURIComponent(id)}`;
    return { kind: 'location', name, href };
  }
  if (/^p-/i.test(code)) {
    const { id, name } = await getItemByCode(code, signal);
    const href = `/app/sales/production?panel=item&id=${encodeURIComponent(id)}`;
    return { kind: 'production', name, href };
  }
  const { id, name } = await resolveCode(code, signal);
  const context = getBorrowingContext();
  if (context) return { kind: 'loan', name, href: withAddedItem(context, id) };
  const href = `/app/inventory?panel=${InventoryOverlays.item}&id=${encodeURIComponent(id)}`;
  return { kind: 'item', name, href };
}
