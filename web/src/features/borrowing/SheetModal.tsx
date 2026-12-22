import { useRef } from 'react';
import { ModalShell } from '../../components/overlay/AppModal';
import { useLast } from '../../components/overlay/useLast';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { CreateFlow } from './CreateFlow';
import { BorrowingOverlays } from './queries';
import { SheetContent } from './SheetDetails';

/**
 * Window of a loan, from its creation (`?modal=sheet-new`) to its details (`?panel=sheet&id=…`).
 * Both share one shell: saving the new sheet moves on to the photos and the signature in place,
 * without closing anything.
 */
export function SheetModal({ canCreate = true }: { canCreate?: boolean }) {
  const create = useRouteOverlay(BorrowingOverlays.create, { keys: ['add'] });
  const sheet = useRouteOverlay(BorrowingOverlays.sheet, { param: 'panel', keys: ['add'] });
  const creating = canCreate && create.isOpen;
  const isOpen = creating || sheet.id !== undefined;
  const id = useLast(isOpen ? (creating ? '' : sheet.id) : undefined);
  // Sheet reached by finishing the creation steps, not opened from the list.
  const created = useRef<string>(undefined);

  return (
    <ModalShell isOpen={isOpen} onClose={creating ? create.close : sheet.close} size="md" fill>
      {id ? (
        <SheetContent key={id} id={id} continued={created.current === id} />
      ) : (
        <CreateFlow
          onClose={create.close}
          onCreated={(newId) => {
            created.current = newId;
            sheet.open({ modal: undefined, add: undefined, id: newId }, { replace: true });
          }}
        />
      )}
    </ModalShell>
  );
}
