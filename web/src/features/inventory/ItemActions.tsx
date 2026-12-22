import { useQueryClient } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Edit01, Flag01, Package, ReverseLeft, ShoppingBag01, Trash01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { moveItem, setItemStatus } from '../../api/inventory';
import { ITEM_STATUSES, type Item, type ItemStatus } from '../../api/inventoryTypes';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { ActionBar } from '../../components/ActionBar';
import { type RowAction, RowActionsMenu } from '../../components/data-table/RowActionsMenu';
import { FormModal } from '../../components/form/FormModal';
import { SelectField, TextInput } from '../../components/form/fields';
import { useFormSave } from '../../components/form/useFormSave';
import { Permissions } from '../../lib/permissions';
import { usePhone } from '../../lib/usePhone';
import { SiteField } from '../common/SiteField';
import { ItemFormDialog } from './ItemFormModal';
import { LocationSelect } from './LocationSelect';
import { inventoryKeys } from './queries';
import { borrowHref, useCanBorrow } from './useCanBorrow';
import { useItemLifecycle } from './useItemLifecycle';

/**
 * Actions of the item details: edit, status, move, then delete / restore / force delete in
 * a menu; phones add borrowing, as the main one. Each is hidden without its permission; `onPurged` runs after a force delete.
 */
export function ItemActions({ item, onPurged }: { item: Item; onPurged: () => void }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const lifecycle = useItemLifecycle();
  const [dialog, setDialog] = useState<'edit' | 'status' | 'move' | null>(null);
  const canUpdate = can(Permissions.inventoryUpdate) && !item.deleted_at;
  const canDelete = can(Permissions.inventoryDelete);
  const phone = usePhone();
  const canBorrow = useCanBorrow(item);
  if (!canUpdate && !canDelete && !(phone && canBorrow)) return null;
  const close = () => setDialog(null);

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
    <>
      <ActionBar
        row={(actions) => (
          <div className="flex flex-wrap items-center gap-2" data-ui>
            {actions}
            <RowActionsMenu actions={more} label={t('inventory.moreActions')} />
          </div>
        )}
        more={more.map((action) => (
          <Button
            key={action.id}
            color={action.destructive ? 'secondary-destructive' : 'secondary'}
            iconLeading={action.destructive ? Trash01 : ReverseLeft}
            onPress={action.onAction}
          >
            {action.label}
          </Button>
        ))}
      >
        {phone && canBorrow && (
          <Button size="md" iconLeading={ShoppingBag01} href={borrowHref(item)}>
            {t('inventory.borrow')}
          </Button>
        )}
        {canUpdate && (
          <Button
            size="sm"
            color="secondary"
            iconLeading={Edit01}
            onPress={() => setDialog('edit')}
          >
            {t('common.edit')}
          </Button>
        )}
        {canUpdate && (
          <Button
            size="sm"
            color="secondary"
            iconLeading={Flag01}
            onPress={() => setDialog('status')}
          >
            {t('inventory.status.title')}
          </Button>
        )}
        {canUpdate && (
          <Button
            size="sm"
            color="secondary"
            iconLeading={Package}
            onPress={() => setDialog('move')}
          >
            {t('inventory.move.open')}
          </Button>
        )}
      </ActionBar>
      {dialog === 'edit' && <ItemFormDialog item={item} onClose={close} onSaved={close} />}
      {dialog === 'status' && <StatusModal item={item} onClose={close} />}
      {dialog === 'move' && <MoveModal item={item} onClose={close} />}
    </>
  );
}

/** Dialog changing the item through one of its dedicated endpoints. */
function useItemSave<I>(
  item: Item,
  onClose: () => void,
  input: I | undefined,
  save: (input: I) => Promise<Item>,
) {
  const client = useQueryClient();
  return useFormSave({
    validate: () => ({ input }),
    save,
    invalidate: [inventoryKeys.lists()],
    onSaved: (next) => {
      client.setQueryData(inventoryKeys.item(item.id), next);
      onClose();
    },
  }).modal;
}

interface DialogProps {
  item: Item;
  onClose: () => void;
}

function StatusModal({ item, onClose }: DialogProps) {
  const { t } = useTranslation();
  const [status, setStatus] = useState<ItemStatus>(item.status);
  const [reason, setReason] = useState('');
  const modal = useItemSave(item, onClose, status === item.status ? undefined : status, (next) =>
    setItemStatus(item.id, next, reason.trim()),
  );
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('inventory.status.title')}
      description={item.name}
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

function MoveModal({ item, onClose }: DialogProps) {
  const { t } = useTranslation();
  const [site, setSite] = useState(item.site_id);
  const [location, setLocation] = useState(item.location_id ?? '');
  const modal = useItemSave(item, onClose, { site, location }, (to) =>
    moveItem(item.id, to.site, to.location),
  );
  return (
    <FormModal
      {...modal}
      onClose={onClose}
      title={t('inventory.move.title')}
      description={item.name}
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
