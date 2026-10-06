import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useId, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { exportSheetsCsv, listSheets } from '../../api/borrowing';
import { SHEET_STATUSES, type SheetFilters, type SheetStatus } from '../../api/borrowingTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { NarrowSearch } from '../../components/NarrowSearch';
import { Pagination } from '../../components/Pagination';
import { formatDateTime } from '../../lib/dates';
import { saveDownload } from '../../lib/download';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { useSites } from '../members/queries';
import { borrowingKeys, statusClass } from './queries';

const PAGE_SIZE = 25;
type Scope = 'mine' | 'all' | 'approval';

/** Borrowing sheets: mine / all (scope) / to approve, filters, search, pagination. */
export function SheetsPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const sites = useSites();
  const id = useId();
  const [scope, setScope] = useState<Scope>('mine');
  const [status, setStatus] = useState<SheetStatus | ''>('');
  const [site, setSite] = useState('');
  const [overdue, setOverdue] = useState(false);
  const [search, setSearch] = useState('');
  const [exportError, setExportError] = useState<unknown>(null);
  const debounced = useDebouncedValue(search.trim(), 300);
  const scopes: Scope[] = [
    'mine',
    'all',
    ...(can(Permissions.borrowingApprove) ? (['approval'] as const) : []),
  ];

  const filters: SheetFilters = {
    mine: scope === 'mine' || undefined,
    status: scope === 'approval' ? 'en_attente_validation' : status || undefined,
    site: site || undefined,
    overdue: overdue || undefined,
    q: debounced.length >= 2 ? debounced : undefined,
  };
  const pager = useCursorPagination(JSON.stringify(filters));
  const query = useQuery({
    queryKey: [...borrowingKeys.lists(), filters, pager.cursor, adminMode],
    queryFn: ({ signal }) =>
      listSheets({ ...filters, cursor: pager.cursor, limit: PAGE_SIZE }, signal),
    placeholderData: keepPreviousData,
  });

  async function onExport() {
    setExportError(null);
    try {
      saveDownload(await exportSheetsCsv(filters));
    } catch (err) {
      setExportError(err);
    }
  }

  return (
    <section aria-labelledby="sheets-title">
      <div className="page-header">
        <h1 id="sheets-title">{t('borrowing.title')}</h1>
        <div className="actions">
          {can(Permissions.borrowingCreate) && (
            <Link to="/app/emprunts/nouveau" className="button button-primary">
              {t('borrowing.create.open')}
            </Link>
          )}
          {can(Permissions.personManage) && (
            <Link to="/app/emprunts/personnes" className="button">
              {t('borrowing.persons.title')}
            </Link>
          )}
          {adminMode && can(Permissions.borrowingReadAll) && (
            <button type="button" className="button" onClick={onExport}>
              {t('borrowing.export')}
            </button>
          )}
        </div>
      </div>
      {exportError ? <ProblemAlert error={exportError} /> : null}
      <fieldset className="tabs scope-toggle">
        <legend className="visually-hidden">{t('borrowing.scope.label')}</legend>
        {scopes.map((s) => (
          <button
            key={s}
            type="button"
            className="tab-link button-reset"
            aria-pressed={scope === s}
            onClick={() => setScope(s)}
          >
            {t(`borrowing.scope.${s}`)}
          </button>
        ))}
      </fieldset>
      <div className="toolbar">
        <NarrowSearch
          value={search}
          onChange={setSearch}
          label={t('borrowing.searchLabel')}
          placeholder={t('borrowing.searchPlaceholder')}
          count={query.data?.items.length}
        />
        {scope !== 'approval' && (
          <div className="field">
            <label htmlFor={`${id}-status`}>{t('borrowing.fields.status')}</label>
            <select
              id={`${id}-status`}
              className="input"
              value={status}
              onChange={(e) => setStatus(e.target.value as SheetStatus)}
            >
              <option value="">{t('inventory.filters.all')}</option>
              {SHEET_STATUSES.map((s) => (
                <option key={s} value={s}>
                  {t(`borrowing.statuses.${s}`)}
                </option>
              ))}
            </select>
          </div>
        )}
        <div className="field">
          <label htmlFor={`${id}-site`}>{t('inventory.fields.site')}</label>
          <select
            id={`${id}-site`}
            className="input"
            value={site}
            onChange={(e) => setSite(e.target.value)}
          >
            <option value="">{t('inventory.filters.all')}</option>
            {sites.data?.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        </div>
        <label className="choice">
          <input type="checkbox" checked={overdue} onChange={(e) => setOverdue(e.target.checked)} />
          {t('borrowing.filters.overdue')}
        </label>
      </div>
      <QueryState query={query} lines={6}>
        {(page) =>
          page.items.length === 0 ? (
            <p className="muted">{t('borrowing.empty')}</p>
          ) : (
            <>
              <ul className="list-plain">
                {page.items.map((sheet) => (
                  <li key={sheet.id}>
                    <span>
                      <Link to="/app/emprunts/$sheetId" params={{ sheetId: sheet.id }}>
                        {sheet.borrower.display_name}
                      </Link>{' '}
                      <span className="muted">
                        {t('borrowing.list.items', { count: sheet.lines.length })} ·{' '}
                        {t('borrowing.list.due', {
                          date: formatDateTime(sheet.due_at, i18n.language),
                        })}
                      </span>
                    </span>
                    <span className={statusClass(sheet)}>
                      {sheet.overdue
                        ? t('borrowing.overdue')
                        : t(`borrowing.statuses.${sheet.status}`)}
                    </span>
                  </li>
                ))}
              </ul>
              <Pagination {...pager.props(page.next_cursor)} />
            </>
          )
        }
      </QueryState>
    </section>
  );
}
