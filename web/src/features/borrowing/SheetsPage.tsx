import { Link } from '@tanstack/react-router';
import { Button } from '@ui/base/buttons/button';
import { Download01, Plus, Users01 } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { exportSheetsCsv, listSheets } from '../../api/borrowing';
import { SHEET_STATUSES, type SheetFilters, type SheetStatus } from '../../api/borrowingTypes';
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
import { usePagedList } from '../../lib/usePagedList';
import {
  useUrlChoice,
  useUrlFilter,
  useUrlSearch,
  useUrlSort,
  useUrlToggle,
} from '../../lib/useUrlFilters';
import { FilterSelect } from '../common/FilterSelect';
import { SiteField } from '../common/SiteField';
import { BorrowingOverlays, borrowingKeys } from './queries';
import { SheetModal } from './SheetModal';
import { SheetStatusBadge } from './SheetStatusBadge';

type Scope = 'mine' | 'all' | 'approval';

/** Borrowing sheets: mine / all / to approve, filters, search, the create stepper and details. */
export function SheetsPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const problem = useProblemMessage();
  const sheetPanel = useRouteOverlay(BorrowingOverlays.sheet, { param: 'panel' });
  const createModal = useRouteOverlay(BorrowingOverlays.create, { keys: ['add'] });
  const [status, setStatus] = useUrlFilter('status');
  const [site, setSite] = useUrlFilter('site');
  const [overdue, setOverdue] = useUrlToggle('overdue');
  const sort = useUrlSort('-created');
  const { text: search, setText: setSearch, q } = useUrlSearch();
  const scopes: Scope[] = [
    'mine',
    'all',
    ...(can(Permissions.borrowingApprove) ? (['approval'] as const) : []),
  ];
  const [scope, setScope] = useUrlChoice('scope', scopes, 'mine');

  const filters: SheetFilters = {
    mine: scope === 'mine' || undefined,
    status: scope === 'approval' ? 'pending_approval' : (status as SheetStatus) || undefined,
    site,
    overdue: overdue || undefined,
    q,
  };
  const list = usePagedList(
    [...borrowingKeys.lists(), adminMode],
    { ...filters, sort: sort.order },
    listSheets,
  );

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
                className="touch-target relative inline-flex min-h-10 items-center gap-1.5 rounded-lg bg-primary px-3.5 font-semibold text-secondary text-sm shadow-xs ring-1 ring-primary ring-inset hover:bg-primary_hover"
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
            count: list.query.data?.items.length,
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
              onChange={setStatus}
            />
          )}
          <SiteField allowAll value={site} onChange={setSite} />
          <div className="flex min-h-10 items-center sm:mb-0.5">
            <CheckboxField
              label={t('borrowing.filters.overdue')}
              checked={overdue}
              onChange={setOverdue}
            />
          </div>
        </FilterBar>
        <DataTable
          {...list}
          {...sort.table}
          label={t('borrowing.title')}
          getRowId={(s) => s.id}
          empty={<EmptyState compact title={t('borrowing.empty')} />}
          onRowAction={(s) => sheetPanel.open({ id: s.id })}
          columns={[
            {
              id: 'borrower',
              header: t('borrowing.fields.borrower'),
              isRowHeader: true,
              className: 'min-w-40 whitespace-normal',
              cell: (s) => (
                <div className="flex min-w-0 flex-col">
                  <span className="break-words">{s.borrower.display_name}</span>
                  <span className="@lg:hidden font-normal text-tertiary text-xs">
                    {t('borrowing.list.items', { count: s.lines.length })} ·{' '}
                    {formatDateTime(s.due_at, i18n.language)}
                  </span>
                  <span className="mt-1 @lg:hidden">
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
              sortable: true,
              header: t('borrowing.fields.due'),
              hideBelow: 'sm',
              className: 'whitespace-nowrap',
              cell: (s) => formatDateTime(s.due_at, i18n.language),
            },
            {
              id: 'status',
              sortable: true,
              header: t('borrowing.fields.status'),
              hideBelow: 'sm',
              cell: (s) => <SheetStatusBadge sheet={s} />,
            },
            {
              id: 'site',
              sortable: true,
              header: t('inventory.fields.site'),
              hideBelow: 'lg',
              cell: (s) => s.site_id,
            },
          ]}
        />
      </div>
      <SheetModal canCreate={can(Permissions.borrowingCreate)} />
    </section>
  );
}
