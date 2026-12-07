import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Flag01, Package } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { moveItem, setItemStatus } from '../../api/inventory';
import { ITEM_STATUSES, type Item, type ItemStatus } from '../../api/inventoryTypes';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { type RowAction, RowActionsMenu } from '../../components/data-table/RowActionsMenu';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { toast } from '../../components/toast';
import { Permissions } from '../../lib/permissions';
import { SiteField } from '../common/SiteField';
import { ItemEditModal } from './ItemFormModal';
import { LocationSelect } from './LocationSelect';
import { inventoryKeys } from './queries';
import { useItemLifecycle } from './useItemLifecycle';

type Dialog = 'edit' | 'status' | 'move' | null;

/**
 * Actions of the item slide-out: edit, status, move, then delete / restore / force delete in
 * a menu. Each is hidden without its permission; `onPurged` runs after a force delete.
 */
export function ItemActions({ item, onPurged }: { item: Item; onPurged: () => void }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const lifecycle = useItemLifecycle();
  const [dialog, setDialog] = useState<Dialog>(null);
  const canUpdate = can(Permissions.inventoryUpdate) && !item.deleted_at;
  const canDelete = can(Permissions.inventoryDelete);
  if (!canUpdate && !canDelete) return null;

  const more: RowAction[] = [];
  if (canDelete && item.deleted_at) {
    more.push({
      id: 'restore',
      label: t('inventory.restore'),
      onAction: () => lifecycle.restore(item),
    });
  }
  if (canDelete && !item.deleted_at) {
    more.push({
      id: 'delete',
      label: t('common.delete'),
      destructive: true,
      onAction: () => void lifecycle.remove(item),
    });
  }
  if (canDelete && adminMode) {
    more.push({
      id: 'purge',
      label: t('inventory.forceDelete'),
      destructive: true,
      onAction: async () => {
        if (await lifecycle.forceRemove(item)) onPurged();
      },
    });
  }

  return (
    <div
      // Phones: the actions stay under the thumb, at the bottom of the item panel.
      className="flex flex-wrap items-center gap-2 max-sm:fixed max-sm:inset-x-0 max-sm:bottom-0 max-sm:z-10 max-sm:justify-center max-sm:border-secondary max-sm:border-t max-sm:bg-primary max-sm:px-2 max-sm:pt-3 max-sm:pb-[max(0.75rem,env(safe-area-inset-bottom))]"
      data-ui
    >
      {canUpdate && (
        <>
          <Button
            size="sm"
            color="secondary"
            iconLeading={Edit01}
            onPress={() => setDialog('edit')}
          >
            {t('common.edit')}
          </Button>
          <Button
            size="sm"
            color="secondary"
            iconLeading={Flag01}
            onPress={() => setDialog('status')}
          >
            {t('inventory.status.title')}
          </Button>
          <Button
            size="sm"
            color="secondary"
            iconLeading={Package}
            onPress={() => setDialog('move')}
          >
            {t('inventory.move.open')}
          </Button>
        </>
      )}
      <RowActionsMenu actions={more} label={t('inventory.moreActions')} />
      <ItemEditModal item={item} isOpen={dialog === 'edit'} onClose={() => setDialog(null)} />
      {dialog === 'status' && <StatusModal item={item} onClose={() => setDialog(null)} />}
      {dialog === 'move' && <MoveModal item={item} onClose={() => setDialog(null)} />}
    </div>
  );
}

function useSaveItem(item: Item, onClose: () => void) {
  const { t } = useTranslation();
  const client = useQueryClient();
  return (next: Item) => {
    client.setQueryData(inventoryKeys.item(item.id), next);
    void client.invalidateQueries({ queryKey: inventoryKeys.lists() });
    toast.success(t('common.saved'));
    onClose();
  };
}

function StatusModal({ item, onClose }: { item: Item; onClose: () => void }) {
  const { t } = useTranslation();
  const [status, setStatus] = useState<ItemStatus>(item.status);
  const [reason, setReason] = useState('');
  const mutation = useMutation({
    mutationFn: () => setItemStatus(item.id, status, reason.trim()),
    onSuccess: useSaveItem(item, onClose),
  });
  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('inventory.status.title')}
      description={item.name}
      onSubmit={() => status !== item.status && mutation.mutate()}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={t('inventory.status.apply')}
      size="sm"
    >
      <SelectField
        label={t('inventory.fields.status')}
        options={ITEM_STATUSES.map((s) => ({ id: s, label: t(`inventory.statuses.${s}`) }))}
        value={status}
        onChange={(s) => setStatus(s as ItemStatus)}
      />
      <TextInput
        label={t('inventory.status.reason')}
        maxLength={500}
        value={reason}
        onChange={setReason}
      />
    </FormModal>
  );
}

function MoveModal({ item, onClose }: { item: Item; onClose: () => void }) {
  const { t } = useTranslation();
  const [site, setSite] = useState(item.site_id);
  const [location, setLocation] = useState(item.location_id ?? '');
  const mutation = useMutation({
    mutationFn: () => moveItem(item.id, site, location),
    onSuccess: useSaveItem(item, onClose),
  });
  return (
    <FormModal
      isOpen
      onOpenChange={(open) => !open && onClose()}
      title={t('inventory.move.title')}
      description={item.name}
      onSubmit={() => mutation.mutate()}
      isSubmitting={mutation.isPending}
      error={mutation.error}
      submitLabel={t('inventory.move.apply')}
    >
      <SiteField
        label={t('inventory.move.site')}
        isRequired
        value={site}
        onChange={(next) => {
          setSite(next);
          setLocation('');
        }}
      />
      <LocationSelect
        key={site}
        site={site}
        value={location}
        label={t('inventory.move.location')}
        onChange={setLocation}
      />
    </FormModal>
  );
}
