import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { exportInventoryCsv, listItems } from '../../api/inventory';
import type { CsvDataset, ItemFilters as Filters } from '../../api/inventoryTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { Pagination } from '../../components/Pagination';
import { saveDownload } from '../../lib/download';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { InventoryImportPanel } from './InventoryImportPanel';
import { ItemBulkBar } from './ItemBulkBar';
import { ItemFilters } from './ItemFilters';
import { ItemsTable } from './ItemsTable';
import { inventoryKeys } from './queries';

const PAGE_SIZE = 25;

export interface InventoryPageProps {
  /** Initial filters (from the URL, e.g. a location breadcrumb link). */
  initial?: Omit<Filters, 'q'>;
}

/** Items list: narrowed search, filters, bulk actions, CSV export and import. */
export function InventoryPage({ initial = {} }: InventoryPageProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const [search, setSearch] = useState('');
  const [filters, setFilters] = useState<Omit<Filters, 'q'>>(initial);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [importOpen, setImportOpen] = useState(false);
  const [exportError, setExportError] = useState<unknown>(null);
  const [exporting, setExporting] = useState(false);

  const debounced = useDebouncedValue(search.trim(), 300);
  const all: Filters = { ...filters, q: debounced.length >= 2 ? debounced : undefined };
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
    setExportError(null);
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
      setExportError(err);
    } finally {
      setExporting(false);
    }
  }

  const canBulk = can(Permissions.inventoryUpdate) || can(Permissions.inventoryDelete);
  return (
    <section aria-labelledby="inventory-title">
      <div className="page-header">
        <h1 id="inventory-title">{t('inventory.title')}</h1>
        <div className="actions">
          {can(Permissions.inventoryCreate) && (
            <>
              <Link to="/app/inventaire/nouveau" className="button button-primary">
                {t('inventory.create')}
              </Link>
              <button
                type="button"
                className="button"
                aria-expanded={importOpen}
                onClick={() => setImportOpen((o) => !o)}
              >
                {t('inventory.import.open')}
              </button>
            </>
          )}
          <button type="button" className="button" disabled={exporting} onClick={onExport}>
            {exporting ? t('inventory.exporting') : t('inventory.export')}
          </button>
          {can(Permissions.locationRead) && (
            <Link to="/app/inventaire/lieux" className="button">
              {t('inventory.locations.title')}
            </Link>
          )}
        </div>
      </div>
      {exportError ? <ProblemAlert error={exportError} /> : null}
      {importOpen && <InventoryImportPanel onClose={() => setImportOpen(false)} />}
      <ItemFilters
        search={search}
        onSearch={setSearch}
        filters={filters}
        onFilters={setFilters}
        count={query.data?.items.length}
      />
      {canBulk && selected.size > 0 && (
        <ItemBulkBar ids={[...selected]} onDone={() => setSelected(new Set())} />
      )}
      <QueryState query={query} lines={6}>
        {(page) => (
          <>
            <ItemsTable
              items={page.items}
              selected={canBulk ? selected : undefined}
              onSelect={setSelected}
            />
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )}
      </QueryState>
    </section>
  );
}
