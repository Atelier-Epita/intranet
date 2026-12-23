import { useQuery } from '@tanstack/react-query';
import { getItem } from '../../../api/projectProduction';
import type { ProductionItem } from '../../../api/projectProductionTypes';
import { useStacked } from '../../../lib/useStacked';
import type { ProductionDialog } from '../overlays';
import { DesignsModal } from './DesignsModal';
import { FailureModal } from './FailureModal';
import { GroupModal } from './GroupModal';
import { parseTarget, type Target } from './items';
import { PrintModal } from './PrintModal';
import { rightsOf, useProductionDialog, useProductionState } from './ProductionContext';
import { productionKeys, useProduction } from './queries';
import { StatusModal } from './StatusModal';

/** What a dialog needs: its target, with the item once read. */
export interface DialogContext {
  target: Target;
  item?: ProductionItem;
  onClose: () => void;
}

/** Item named by the target; undefined while it loads, null when the target is something else. */
function useTargetItem(target: Target, enabled: boolean) {
  const id = target.kind === 'item' ? target.id : '';
  const query = useQuery({
    queryKey: productionKeys.item(id),
    queryFn: ({ signal }) => getItem(id, signal),
    enabled: enabled && id !== '',
  });
  return target.kind === 'item' ? query.data : null;
}

function useDialog(name: ProductionDialog) {
  const { selected } = useProductionState();
  const overlay = useProductionDialog(name);
  const isOpen = useStacked(overlay.isOpen, 2);
  const target = parseTarget(overlay.id);
  const item = useTargetItem(target, isOpen);
  // A link to a selection that is gone (reload) opens nothing.
  const ready = isOpen && item !== undefined && (target.kind !== 'selection' || selected.size > 0);
  return { isOpen, ready, target, item: item ?? undefined, onClose: overlay.close };
}

/**
 * Dialogs of the production named by the URL, over the project and its item window. Those about one
 * item only need the item: who scans a label may not be allowed to read its project.
 */
export function ProductionDialogs({
  project,
  canBuy,
}: {
  project: string;
  /** May add needs to the project. */
  canBuy: boolean;
}) {
  const { selected } = useProductionState();
  const status = useDialog('production-status');
  const print = useDialog('production-print');
  const group = useDialog('production-group');
  const designs = useDialog('production-designs');
  const failure = useDialog('production-failure');
  const anyOpen = [status, print, group, designs, failure].some((d) => d.isOpen);
  const { data, isPending } = useProduction(project, anyOpen);
  // Refused to who may only read items; what is about the whole project then stays closed.
  if (isPending) return null;
  const rights = rightsOf(data);
  const lines = data?.lines ?? [];
  const itemCan = (item: ProductionItem, action: string) =>
    !data?.locked && item.capabilities[action] === true;
  return (
    <>
      {status.ready && (status.item ? itemCan(status.item, 'update_task') : rights.task) && (
        <StatusModal project={project} lines={lines} {...status} />
      )}
      {print.ready && (print.item || data) && (
        <PrintModal project={project} lines={lines} canPrint={rights.print} {...print} />
      )}
      {group.ready && rights.update && selected.size > 1 && (
        <GroupModal project={project} onClose={group.onClose} />
      )}
      {designs.isOpen && rights.update && (
        <DesignsModal project={project} lines={lines} {...designs} />
      )}
      {failure.item && failure.isOpen && itemCan(failure.item, 'report_failure') && (
        <FailureModal item={failure.item} canBuy={canBuy} onClose={failure.onClose} />
      )}
    </>
  );
}
