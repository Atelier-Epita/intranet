import { useQueryClient } from '@tanstack/react-query';
import { useNavigate } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { createItem, getItem, updateItem } from '../../api/inventory';
import type { Item } from '../../api/inventoryTypes';
import { FormModal } from '../../components/form/FormModal';
import { LoadedForm } from '../../components/form/LoadedForm';
import { useFormSave } from '../../components/form/useFormSave';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { ItemFormFields } from './ItemFormFields';
import { EMPTY_ITEM, toInput, toPatch, validateItem, valuesOf } from './itemForm';
import { InventoryOverlays, inventoryKeys, itemPanelSearch } from './queries';

interface ItemFormDialogProps {
  onClose: () => void;
  /** Item being edited; creation without it. */
  item?: Item;
  onSaved: (item: Item) => void;
}

/** Create / edit form of an item in a modal (validation, server field errors, concurrency). */
export function ItemFormDialog({ onClose, item, onSaved }: ItemFormDialogProps) {
  const { t } = useTranslation();
  const client = useQueryClient();
  const [values, setValues] = useState(() => (item ? valuesOf(item) : EMPTY_ITEM));
  const { errors, modal } = useFormSave({
    validate: () => ({ input: values, errors: validateItem(values, !item) }),
    save: (v) => (item ? updateItem(item.id, toPatch(v, item.version)) : createItem(toInput(v))),
    invalidate: [inventoryKeys.lists()],
    success: (saved) => (item ? t('common.saved') : t('inventory.created', { name: saved.name })),
    onSaved: (saved) => {
      client.setQueryData(inventoryKeys.item(saved.id), saved);
      onSaved(saved);
    },
  });

  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={item ? t('inventory.editTitle') : t('inventory.createTitle')}
      description={item ? `${item.name} · ${item.short_code}` : undefined}
      submitLabel={item ? t('common.save') : t('inventory.create')}
      size="lg"
    >
      <ItemFormFields values={values} onChange={setValues} errors={errors} create={!item} />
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
      onClose={overlay.close}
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
  if (!overlay.isOpen || !overlay.id) return null;
  return (
    <LoadedForm
      id={overlay.id}
      queryKey={inventoryKeys.item}
      load={getItem}
      onClose={overlay.close}
      title={t('inventory.editTitle')}
      lines={6}
    >
      {(item) => <ItemFormDialog item={item} onClose={overlay.close} onSaved={overlay.close} />}
    </LoadedForm>
  );
}
