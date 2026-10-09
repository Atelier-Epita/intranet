import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createItem, updateItem } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { QueryState } from '../../app/QueryState';
import { mergeFieldErrors } from '../../components/form/errors';
import { FormModal } from '../../components/form/FormModal';
import { AppModal } from '../../components/overlay/AppModal';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { toast } from '../../components/toast';
import { ItemFormFields } from './ItemFormFields';
import { EMPTY_ITEM, toInput, toPatch, validateItem, valuesOf } from './itemForm';
import { InventoryOverlays, inventoryKeys, itemPanelSearch, useItem } from './queries';

interface ItemFormDialogProps {
  onOpenChange: (open: boolean) => void;
  /** Item being edited; creation without it. */
  item?: Item;
  onSaved: (item: Item) => void;
}

/** Create / edit form of an item in a modal (validation, server field errors, concurrency). */
function ItemFormDialog({ onOpenChange, item, onSaved }: ItemFormDialogProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [values, setValues] = useState(() => (item ? valuesOf(item) : EMPTY_ITEM));
  const [errors, setErrors] = useState<Record<string, string>>({});
  const mutation = useMutation({
    mutationFn: () =>
      item ? updateItem(item.id, toPatch(values, item.version)) : createItem(toInput(values)),
    onSuccess: (saved) => {
      client.setQueryData(inventoryKeys.item(saved.id), saved);
      void client.invalidateQueries({ queryKey: inventoryKeys.lists() });
      toast.success(item ? t('common.saved') : t('inventory.created', { name: saved.name }));
      onSaved(saved);
    },
  });

  function submit() {
    const found = validateItem(values, !item);
    setErrors(found);
    if (Object.keys(found).length === 0) mutation.mutate();
  }

  return (
    <FormModal
      isOpen
      onOpenChange={onOpenChange}
      title={item ? t('inventory.editTitle') : t('inventory.createTitle')}
      description={item ? `${item.name} · ${item.short_code}` : undefined}
      onSubmit={submit}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={item ? t('common.save') : t('inventory.create')}
      size="lg"
    >
      <ItemFormFields
        values={values}
        onChange={setValues}
        errors={mergeFieldErrors(errors, mutation.error)}
        create={!item}
      />
    </FormModal>
  );
}

/** Creation modal (`?modal=item-new`); the new item then opens in its slide-out. */
export function ItemCreateModal() {
  const overlay = useRouteOverlay(InventoryOverlays.create);
  const navigate = useNavigate();
  if (!overlay.isOpen) return null;
  return (
    <ItemFormDialog
      onOpenChange={overlay.onOpenChange}
      onSaved={(saved) =>
        void navigate({ to: '/app/inventory', search: itemPanelSearch(saved.id), replace: true })
      }
    />
  );
}

/** Edition modal driven by the URL (`?modal=item-edit&id=…`), e.g. from a table row. */
export function ItemEditRouteModal() {
  const { t } = useTranslation();
  const overlay = useRouteOverlay(InventoryOverlays.edit);
  const query = useItem(overlay.id);
  if (!overlay.isOpen) return null;
  if (query.data) {
    return (
      <ItemFormDialog
        item={query.data}
        onOpenChange={overlay.onOpenChange}
        onSaved={overlay.close}
      />
    );
  }
  return (
    <AppModal isOpen onOpenChange={overlay.onOpenChange} title={t('inventory.editTitle')}>
      <QueryState query={query} lines={6}>
        {() => null}
      </QueryState>
    </AppModal>
  );
}

/** Edition modal opened from the item slide-out (local state, the panel stays in the URL). */
export function ItemEditModal({
  item,
  isOpen,
  onClose,
}: {
  item: Item;
  isOpen: boolean;
  onClose: () => void;
}) {
  if (!isOpen) return null;
  return (
    <ItemFormDialog item={item} onOpenChange={(open) => !open && onClose()} onSaved={onClose} />
  );
}
