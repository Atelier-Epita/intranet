import { getItem } from '../../../api/projectProduction';
import { getOrder } from '../../../api/sales';
import { searchText } from '../../../lib/searchText';
import { itemHref } from '../overlays';

/**
 * Where a link to the former production page of the sales leads now: the item or the order it named,
 * in the project producing it; else the list of projects.
 */
export async function oldProductionLink(search: Record<string, unknown>): Promise<string> {
  const id = search.panel === 'item' ? searchText(search.id) : undefined;
  const order = searchText(search.order);
  try {
    if (id) return itemHref(await getItem(id));
    const project = order && (await getOrder(order)).project_id;
    if (project) {
      return `/app/projects?${new URLSearchParams({ panel: 'project', id: project, tab: 'production' })}`;
    }
  } catch {
    // Unknown, or not readable by the caller.
  }
  return '/app/projects';
}
