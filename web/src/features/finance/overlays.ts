import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { searchText } from '../../lib/searchText';

/**
 * Search parameters of the finance list pages (filters live in the page state):
 * `panel` + `id` open a document slide-out, `modal` a form or action modal; `doc` names the
 * document of an editor modal (`new` to create one) so closing it keeps the slide-out `id`.
 */
export interface FinanceSearch {
  panel?: string;
  modal?: string;
  id?: string;
  doc?: string;
  tab?: string;
}

/** Parses the search parameters of a finance list route. */
export function parseFinanceSearch(search: Record<string, unknown>): FinanceSearch {
  return {
    panel: searchText(search.panel),
    modal: searchText(search.modal),
    id: searchText(search.id),
    doc: searchText(search.doc),
    tab: searchText(search.tab),
  };
}

/** Sentinel `doc` / `id` value of the creation modals. */
export const NEW = 'new';

export type FinancePanel = 'quote' | 'invoice' | 'purchase' | 'expense';

/** Document slide-out: `?panel=<kind>&id=<id>`. */
export function useFinancePanel(kind: FinancePanel) {
  return useRouteOverlay(kind, { param: 'panel', keys: ['tab'] });
}

/** Editor or action modal: `?modal=<name>&doc=<id|new>`, over the list or a slide-out. */
export function useDocModal(name: string) {
  return useRouteOverlay(name, { idKey: 'doc' });
}
