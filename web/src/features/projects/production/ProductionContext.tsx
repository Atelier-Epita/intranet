import { createContext, type ReactNode, useCallback, useContext, useMemo, useState } from 'react';
import type { ProductionItem } from '../../../api/projectProductionTypes';
import { useRouteOverlay } from '../../../components/overlay/useRouteOverlay';
import type { ProductionDialog } from '../overlays';
import { type StatusActions, useStatusChange } from './useStatusChange';

/** What the caller may do on the whole production; nothing changes once the order is closed. */
export interface ProductionRights {
  update: boolean;
  task: boolean;
  fail: boolean;
  print: boolean;
}

interface ProductionState extends StatusActions {
  /** Items picked in the tree, by ID. */
  selected: ReadonlyMap<string, ProductionItem>;
  select: (items: readonly ProductionItem[], on: boolean) => void;
  clear: () => void;
}

const Context = createContext<ProductionState | null>(null);

/** Selection and pending changes shared by the production tab, the item window and the dialogs. */
export function ProductionProvider({
  projectId,
  children,
}: {
  projectId: string;
  children: ReactNode;
}) {
  const [selected, setSelected] = useState<ReadonlyMap<string, ProductionItem>>(new Map());
  const [shown, setShown] = useState(projectId);
  if (shown !== projectId) {
    // Another project: its items are not the ones picked.
    setShown(projectId);
    setSelected(new Map());
  }
  const status = useStatusChange();
  const select = useCallback((items: readonly ProductionItem[], on: boolean) => {
    setSelected((current) => {
      const next = new Map(current);
      for (const item of items) {
        if (on) next.set(item.id, item);
        else next.delete(item.id);
      }
      return next;
    });
  }, []);
  const clear = useCallback(() => setSelected(new Map()), []);
  const value = useMemo(
    () => ({ ...status, selected, select, clear }),
    [status, selected, select, clear],
  );
  return <Context.Provider value={value}>{children}</Context.Provider>;
}

export function useProductionState(): ProductionState {
  const value = useContext(Context);
  if (!value) throw new Error('ProductionProvider is missing');
  return value;
}

/** Window of an item: `?modal=production-item&item=<id>`, over the project. */
export const useItemModal = () => useRouteOverlay('production-item', { idKey: 'item' });

/** Dialog of the production, about `on` (see `parseTarget`): `?dialog=<name>&on=<target>`. */
export const useProductionDialog = (name: ProductionDialog) =>
  useRouteOverlay(name, { param: 'dialog', idKey: 'on' });

/** Rights of the caller, from the dashboard of the project. */
export function rightsOf(
  data: { locked: boolean; capabilities?: Record<string, boolean> } | undefined,
): ProductionRights {
  const { locked = false, capabilities = {} } = data ?? {};
  return {
    update: !locked && capabilities.update === true,
    task: !locked && capabilities.update_task === true,
    fail: !locked && capabilities.report_failure === true,
    // Labels change nothing: they stay available.
    print: capabilities.print === true,
  };
}
