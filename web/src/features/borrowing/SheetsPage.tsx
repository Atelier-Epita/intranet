import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Download01, Plus, Users01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { exportSheetsCsv, listSheets } from '../../api/borrowing';
import {
  SHEET_STATUSES,
  type Sheet,
  type SheetFilters,
  type SheetStatus,
} from '../../api/borrowingTypes';
import { useProblemMessage } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { CheckboxField } from '../../components/form/fields';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { Tabs, tabPanelProps } from '../../components/Tabs';
import { toast } from '../../components/toast';
import { formatDateTime } from '../../lib/dates';
import { saveDownload } from '../../lib/download';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { FilterSelect } from '../common/FilterSelect';
import { SiteField } from '../common/SiteField';
import { BorrowingOverlays, borrowingKeys } from './queries';
import { SheetCreateModal } from './SheetCreateModal';
import { SheetSlideout } from './SheetSlideout';
import { SheetStatusBadge } from './SheetStatusBadge';

const PAGE_SIZE = 25;
type Scope = 'mine' | 'all' | 'approval';

/** Borrowing sheets: mine / all / to approve, filters, search, the create stepper and slide-out. */
export function SheetsPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const problem = useProblemMessage();
  const sheetPanel = useRouteOverlay(BorrowingOverlays.sheet, { param: 'panel' });
  const createModal = useRouteOverlay(BorrowingOverlays.create, { keys: ['add'] });
  const [scope, setScope] = useState<Scope>('mine');
  const [status, setStatus] = useState<SheetStatus | ''>('');
  const [site, setSite] = useState('');
  const [overdue, setOverdue] = useState(false);
  const [search, setSearch] = useState('');
  const debounced = useDebouncedValue(search.trim(), 300);
  const scopes: Scope[] = [
    'mine',
    'all',
    ...(can(Permissions.borrowingApprove) ? (['approval'] as const) : []),
  ];

  const filters: SheetFilters = {
    mine: scope === 'mine' || undefined,
    status: scope === 'approval' ? 'pending_approval' : status || undefined,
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
    try {
      saveDownload(await exportSheetsCsv(filters));
    } catch (err) {
      toast.error(problem(err));
    }
  }

  const active = search !== '' || status !== '' || site !== '' || overdue;
  return (
    <section aria-labelledby="sheets-title" data-ui>
      <PageHeader
        titleId="sheets-title"
        title={t('borrowing.title')}
        actions={
          <>
            {can(Permissions.personManage) && (
              <Link
                to="/app/borrowing/people"
                className="inline-flex min-h-10 items-center gap-1.5 rounded-lg bg-primary px-3.5 font-semibold text-secondary text-sm shadow-xs ring-1 ring-primary ring-inset hover:bg-primary_hover"
              >
                <Users01 className="size-5 text-fg-quaternary" aria-hidden="true" />
                {t('borrowing.persons.title')}
              </Link>
            )}
            {adminMode && can(Permissions.borrowingReadAll) && (
              <Button color="secondary" size="md" iconLeading={Download01} onPress={onExport}>
                {t('borrowing.export')}
              </Button>
            )}
            {can(Permissions.borrowingCreate) && (
              <Button size="md" iconLeading={Plus} onPress={() => createModal.open()}>
                {t('borrowing.create.open')}
              </Button>
            )}
          </>
        }
      />
      <Tabs
        label={t('borrowing.scope.label')}
        tabs={scopes.map((s) => ({ key: s, label: t(`borrowing.scope.${s}`) }))}
        value={scope}
        onChange={setScope}
        idPrefix="sheets"
      />
      <div {...tabPanelProps('sheets', scope)} className="outline-none">
        <FilterBar
          search={{
            value: search,
            onChange: setSearch,
            count: query.data?.items.length,
            label: t('borrowing.searchLabel'),
            placeholder: t('borrowing.searchPlaceholder'),
          }}
          onReset={
            active
              ? () => {
                  setSearch('');
                  setStatus('');
                  setSite('');
                  setOverdue(false);
                }
              : undefined
          }
        >
          {scope !== 'approval' && (
            <FilterSelect
              label={t('borrowing.fields.status')}
              value={status}
              options={SHEET_STATUSES.map((s) => ({ id: s, label: t(`borrowing.statuses.${s}`) }))}
              onChange={(v) => setStatus(v as SheetStatus | '')}
            />
          )}
          <SiteField allowAll label={t('inventory.fields.site')} value={site} onChange={setSite} />
          <div className="flex min-h-10 items-center sm:mb-0.5">
            <CheckboxField
              label={t('borrowing.filters.overdue')}
              checked={overdue}
              onChange={setOverdue}
            />
          </div>
        </FilterBar>
        <DataTable<Sheet>
          label={t('borrowing.title')}
          rows={query.data?.items}
          getRowId={(s) => s.id}
          isLoading={query.isPending}
          error={query.error}
          onRetry={() => void query.refetch()}
          empty={<EmptyState compact title={t('borrowing.empty')} />}
          onRowAction={(s) => sheetPanel.open({ id: s.id })}
          pagination={pager.props(query.data?.next_cursor)}
          columns={[
            {
              id: 'borrower',
              header: t('borrowing.fields.borrower'),
              isRowHeader: true,
              className: 'min-w-40 whitespace-normal',
              cell: (s) => (
                <div className="flex min-w-0 flex-col">
                  <span className="break-words">{s.borrower.display_name}</span>
                  <span className="font-normal text-tertiary text-xs sm:hidden">
                    {t('borrowing.list.items', { count: s.lines.length })} ·{' '}
                    {formatDateTime(s.due_at, i18n.language)}
                  </span>
                  <span className="mt-1 sm:hidden">
                    <SheetStatusBadge sheet={s} />
                  </span>
                </div>
              ),
            },
            {
              id: 'items',
              header: t('borrowing.list.itemsHeader'),
              hideBelow: 'sm',
              cell: (s) => t('borrowing.list.items', { count: s.lines.length }),
            },
            {
              id: 'due',
              header: t('borrowing.fields.due'),
              hideBelow: 'sm',
              className: 'whitespace-nowrap',
              cell: (s) => formatDateTime(s.due_at, i18n.language),
            },
            {
              id: 'status',
              header: t('borrowing.fields.status'),
              hideBelow: 'sm',
              cell: (s) => <SheetStatusBadge sheet={s} />,
            },
            {
              id: 'site',
              header: t('inventory.fields.site'),
              hideBelow: 'lg',
              cell: (s) => s.site_id,
            },
          ]}
        />
      </div>
      <SheetSlideout />
      {can(Permissions.borrowingCreate) && <SheetCreateModal />}
    </section>
  );
}
