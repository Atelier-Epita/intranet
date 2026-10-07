import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { exportMembersCsv, listMembers } from '../../api/members';
import type { MemberFilters as Filters } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { Pagination } from '../../components/Pagination';
import { saveDownload } from '../../lib/download';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { BulkBar } from './BulkBar';
import { ImportPanel } from './ImportPanel';
import { MemberFilters } from './MemberFilters';
import { MembersTable } from './MembersTable';
import { memberKeys } from './queries';

const PAGE_SIZE = 25;

/** Members list: narrowed search, filters, bulk actions, CSV export and import. */
export function MembersPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const [search, setSearch] = useState('');
  const [filters, setFilters] = useState<Omit<Filters, 'q'>>({});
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
    queryKey: [...memberKeys.lists(), all, pager.cursor, adminMode],
    queryFn: ({ signal }) =>
      listMembers({ ...all, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });

  async function onExport() {
    setExporting(true);
    setExportError(null);
    try {
      saveDownload(await exportMembersCsv(all));
    } catch (err) {
      setExportError(err);
    } finally {
      setExporting(false);
    }
  }

  return (
    <section aria-labelledby="members-title">
      <div className="page-header">
        <h1 id="members-title">{t('members.title')}</h1>
        <div className="actions">
          {can(Permissions.membersCreate) && (
            <>
              <Link to="/app/membres/nouveau" className="button button-primary">
                {t('members.create')}
              </Link>
              <button
                type="button"
                className="button"
                aria-expanded={importOpen}
                onClick={() => setImportOpen((o) => !o)}
              >
                {t('members.import.open')}
              </button>
            </>
          )}
          {can(Permissions.membersExport) && (
            <button type="button" className="button" disabled={exporting} onClick={onExport}>
              {exporting ? t('members.exporting') : t('members.export')}
            </button>
          )}
        </div>
      </div>
      {exportError ? <ProblemAlert error={exportError} /> : null}
      {importOpen && <ImportPanel onClose={() => setImportOpen(false)} />}
      <MemberFilters
        search={search}
        onSearch={setSearch}
        filters={filters}
        onFilters={setFilters}
        count={query.data?.items.length}
      />
      {selected.size > 0 && <BulkBar ids={[...selected]} onDone={() => setSelected(new Set())} />}
      <QueryState query={query} lines={6}>
        {(page) => (
          <>
            <MembersTable members={page.items} selected={selected} onSelect={setSelected} />
            <Pagination {...pager.props(page.next_cursor)} />
          </>
        )}
      </QueryState>
    </section>
  );
}
