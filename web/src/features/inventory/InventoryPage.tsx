import { Button } from '@ui/base/buttons/button';
import { Download01, MarkerPin01, Plus, Upload01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { exportInventoryCsv, listItems } from '../../api/inventory';
import type { BulkAction, CsvDataset, Item } from '../../api/inventoryTypes';
import { useProblemMessage } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { DataTable, type RowAction } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { toast } from '../../components/toast';
import { saveDownload } from '../../lib/download';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useSearchText } from '../../lib/useSearchText';
import { ImportModal } from './ImportModal';
import { type Filters, InventoryFilters } from './InventoryFilters';
import { ItemBulkModal } from './ItemBulkModal';
import { ItemDetails } from './ItemDetails';
import { ItemCreateModal, ItemEditRouteModal } from './ItemFormModal';
import { useItemColumns } from './itemColumns';
import { LocationDetails } from './LocationDetails';
import { LocationsDetails } from './LocationsDetails';
import { InventoryOverlays, inventoryKeys } from './queries';
import { useItemLifecycle } from './useItemLifecycle';

/**
 * Items list: narrowed search, filters, bulk actions, CSV export / import and overlays.
 * `initial` filters come from the URL, e.g. a location breadcrumb link.
 */
export function InventoryPage({ initial = {} }: { initial?: Filters }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const problem = useProblemMessage();
  const lifecycle = useItemLifecycle();
  const columns = useItemColumns();
  const itemPanel = useRouteOverlay(InventoryOverlays.item, { param: 'panel', keys: ['tab'] });
  const createModal = useRouteOverlay(InventoryOverlays.create);
  const editModal = useRouteOverlay(InventoryOverlays.edit);
  const importModal = useRouteOverlay(InventoryOverlays.import);
  const locationsPanel = useRouteOverlay(InventoryOverlays.locations, { param: 'panel' });
  const { text: search, setText: setSearch, q } = useSearchText();
  const [filters, setFilters] = useState<Filters>(initial);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [bulk, setBulk] = useState<BulkAction | null>(null);
  const [exporting, setExporting] = useState(false);

  const all = {
    ...filters,
    category: filters.category?.trim(),
    tag: filters.tag?.trim(),
    q,
  };
  const resetKey = JSON.stringify(all);
  const [selectionKey, setSelectionKey] = useState(resetKey);
  if (selectionKey !== resetKey) {
    setSelectionKey(resetKey);
    setSelected(new Set());
  }

  const list = usePagedList([...inventoryKeys.lists(), adminMode], all, listItems);

  async function onExport() {
    setExporting(true);
    const dataset: CsvDataset = all.kind === 'consumable' ? 'consumables' : 'items';
    const { include_deleted: _, kind, ...exported } = all;
    try {
      saveDownload(
        await exportInventoryCsv(dataset, {
          ...exported,
          kind: dataset === 'items' ? kind : undefined,
        }),
      );
    } catch (err) {
      toast.error(problem(err));
    } finally {
      setExporting(false);
    }
  }

  const canUpdate = can(Permissions.inventoryUpdate);
  const canDelete = can(Permissions.inventoryDelete);
  const bulkChoices: BulkAction[] = [
    ...(canUpdate ? (['update', 'move', 'status'] as const) : []),
    ...(canDelete ? (['delete', 'restore'] as const) : []),
  ];

  function rowActions(item: Item): RowAction[] {
    const actions: RowAction[] = [
      { id: 'open', label: t('inventory.open'), onAction: () => itemPanel.open({ id: item.id }) },
    ];
    if (canUpdate && !item.deleted_at) {
      actions.push({
        id: 'edit',
        label: t('common.edit'),
        onAction: () => editModal.open({ id: item.id }),
      });
    }
    if (canDelete && !item.deleted_at) {
      actions.push({
        id: 'delete',
        label: t('common.delete'),
        destructive: true,
        onAction: () => void lifecycle.remove(item),
      });
    }
    if (canDelete && item.deleted_at) {
      actions.push({
        id: 'restore',
        label: t('inventory.restore'),
        onAction: () => void lifecycle.restore(item),
      });
    }
    return actions;
  }

  return (
    <section aria-labelledby="inventory-title" data-ui>
      <PageHeader
        titleId="inventory-title"
        title={t('inventory.title')}
        actions={
          <>
            {can(Permissions.locationRead) && (
              <Button
                color="secondary"
                size="md"
                iconLeading={MarkerPin01}
                onPress={() => locationsPanel.open()}
              >
                {t('inventory.locations.title')}
              </Button>
            )}
            <Button
              color="secondary"
              size="md"
              iconLeading={Download01}
              className="max-sm:hidden"
              isLoading={exporting}
              onPress={onExport}
            >
              {t('inventory.export')}
            </Button>
            {can(Permissions.inventoryCreate) && (
              <>
                <Button
                  color="secondary"
                  size="md"
                  iconLeading={Upload01}
                  className="max-sm:hidden"
                  onPress={() => importModal.open()}
                >
                  {t('inventory.import.open')}
                </Button>
                <Button size="md" iconLeading={Plus} onPress={() => createModal.open()}>
                  {t('inventory.create')}
                </Button>
              </>
            )}
          </>
        }
      />
      <InventoryFilters
        search={search}
        onSearch={setSearch}
        filters={filters}
        onFilters={setFilters}
        count={list.query.data?.items.length}
      />
      <DataTable
        {...list}
        label={t('inventory.title')}
        columns={columns}
        getRowId={(item) => item.id}
        empty={<EmptyState compact title={t('inventory.empty')} />}
        onRowAction={(item) => itemPanel.open({ id: item.id })}
        rowActions={rowActions}
        selectedIds={bulkChoices.length > 0 ? selected : undefined}
        onSelectionChange={bulkChoices.length > 0 ? setSelected : undefined}
        bulkActions={() =>
          bulkChoices.map((action) => (
            <Button
              key={action}
              size="sm"
              color={action === 'delete' ? 'secondary-destructive' : 'secondary'}
              onPress={() => setBulk(action)}
            >
              {t(`inventory.bulk.actions.${action}`)}
            </Button>
          ))
        }
      />
      {bulk && (
        <ItemBulkModal
          action={bulk}
          ids={[...selected]}
          onClose={() => setBulk(null)}
          onDone={() => setSelected(new Set())}
        />
      )}
      <ItemDetails />
      {can(Permissions.inventoryCreate) && <ItemCreateModal />}
      {canUpdate && <ItemEditRouteModal />}
      {can(Permissions.inventoryCreate) && <ImportModal />}
      {can(Permissions.locationRead) && (
        <>
          <LocationsDetails />
          <LocationDetails />
        </>
      )}
    </section>
  );
}
