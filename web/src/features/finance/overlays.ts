import { useNavigate, useRouterState } from '@tanstack/react-router';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';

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

const str = (v: unknown) => (typeof v === 'string' && v ? v : undefined);

/** Parses the search parameters of a finance list route. */
export function parseFinanceSearch(search: Record<string, unknown>): FinanceSearch {
  return {
    panel: str(search.panel),
    modal: str(search.modal),
    id: str(search.id),
    doc: str(search.doc),
    tab: str(search.tab),
  };
}

/** Sentinel `doc` / `id` value of the creation modals. */
export const NEW = 'new';

export type FinancePanel = 'quote' | 'invoice' | 'purchase' | 'expense';

/** Document slide-out: `?panel=<kind>&id=<id>`. */
export function useFinancePanel(kind: FinancePanel) {
  return useRouteOverlay(kind, { param: 'panel', keys: ['tab'] });
}

/** Editor modal of a document: `?modal=<name>&doc=<id|new>` (over the list or the slide-out). */
export function useEditorModal(name: string) {
  return useRouteOverlay(name, { idKey: 'doc' });
}

/** Action modal acting on the document of the open slide-out (`?modal=<name>`). */
export function useActionModal(name: string) {
  return useRouteOverlay(name, { idKey: 'doc' });
}

/** A string search parameter of the current page and its setter (replaces the history entry). */
export function useSearchParam(key: string): [string | undefined, (value?: string) => void] {
  const navigate = useNavigate();
  const value = useRouterState({
    select: (s) => (s.location.search as Record<string, unknown>)[key],
  });
  const set = (next?: string) =>
    void navigate({
      to: '.',
      search: (prev: Record<string, unknown>) => ({ ...prev, [key]: next || undefined }),
      replace: true,
    } as never);
  return [typeof value === 'string' && value ? value : undefined, set];
}
