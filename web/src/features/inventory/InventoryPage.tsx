import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Download01, MarkerPin01, Plus, Upload01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { exportInventoryCsv, listItems } from '../../api/inventory';
import type { BulkAction, CsvDataset, Item, ItemFilters } from '../../api/inventoryTypes';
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
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { ImportModal } from './ImportModal';
import { type Filters, InventoryFilters } from './InventoryFilters';
import { ItemBulkModal } from './ItemBulkModal';
import { ItemCreateModal, ItemEditRouteModal } from './ItemFormModal';
import { ItemSlideout } from './ItemSlideout';
import { useItemColumns } from './itemColumns';
import { LocationsSlideout } from './LocationsSlideout';
import { InventoryOverlays, inventoryKeys } from './queries';
import { useItemLifecycle } from './useItemLifecycle';

const PAGE_SIZE = 25;

export interface InventoryPageProps {
  /** Initial filters (from the URL, e.g. a location breadcrumb link). */
  initial?: Filters;
}

/** Items list: narrowed search, filters, bulk actions, CSV export / import and overlays. */
export function InventoryPage({ initial = {} }: InventoryPageProps) {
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
  const [search, setSearch] = useState('');
  const [filters, setFilters] = useState<Filters>(initial);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [bulk, setBulk] = useState<BulkAction | null>(null);
  const [exporting, setExporting] = useState(false);

  const debounced = useDebouncedValue(search.trim(), 300);
  const all: ItemFilters = {
    ...filters,
    category: filters.category?.trim() || undefined,
    tag: filters.tag?.trim() || undefined,
    q: debounced.length >= 2 ? debounced : undefined,
  };
  const resetKey = JSON.stringify(all);
  const pager = useCursorPagination(resetKey);
  const [selectionKey, setSelectionKey] = useState(resetKey);
  if (selectionKey !== resetKey) {
    setSelectionKey(resetKey);
    setSelected(new Set());
  }

  const query = useQuery({
    queryKey: [...inventoryKeys.lists(), all, pager.cursor, adminMode],
    queryFn: ({ signal }) => listItems({ ...all, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });

  async function onExport() {
    setExporting(true);
    const dataset: CsvDataset = all.kind === 'consumable' ? 'consumables' : 'items';
    const { q, site, location, status, category, tag, project, low_stock } = all;
    try {
      saveDownload(
        await exportInventoryCsv(dataset, {
          q,
          site,
          location,
          status,
          category,
          tag,
          project,
          low_stock,
          kind: dataset === 'items' ? all.kind : undefined,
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
        count={query.data?.items.length}
      />
      <DataTable<Item>
        label={t('inventory.title')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(item) => item.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => void query.refetch()}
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
        pagination={pager.props(query.data?.next_cursor)}
      />
      <ItemBulkModal
        action={bulk}
        ids={[...selected]}
        onClose={() => setBulk(null)}
        onDone={() => setSelected(new Set())}
      />
      <ItemSlideout />
      {can(Permissions.inventoryCreate) && <ItemCreateModal />}
      {canUpdate && <ItemEditRouteModal />}
      {can(Permissions.inventoryCreate) && <ImportModal />}
      {can(Permissions.locationRead) && <LocationsSlideout />}
    </section>
  );
}
