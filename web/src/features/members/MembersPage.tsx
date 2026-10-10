import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Download01, Plus, Upload01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { exportMembersCsv, listMembers } from '../../api/members';
import { type BulkResult, type Member, type MemberFilters, POLES } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { SelectField, ToggleField } from '../../components/form/fields';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { StatusBadge } from '../../components/StatusBadge';
import { saveDownload } from '../../lib/download';
import { Permissions } from '../../lib/permissions';
import { useCursorPagination } from '../../lib/useCursorPagination';
import { useDebouncedValue } from '../../lib/useDebouncedValue';
import { BulkActions } from './BulkActions';
import { ImportWizard } from './ImportWizard';
import { MemberCreateModal } from './MemberCreateModal';
import { MemberEditModal } from './MemberEditModal';
import { MemberPanel } from './MemberPanel';
import { useMemberEditModal, useMemberPanel } from './overlays';
import { memberKeys, memberName, siteNames, statusLabel, useSites, useStatuses } from './queries';

const PAGE_SIZE = 25;
const ALL = 'all';

/** Members list: narrowed search, filters, bulk actions, CSV export and import. */
export function MembersPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const statuses = useStatuses();
  const sites = useSites();
  const panel = useMemberPanel();
  const create = useRouteOverlay('member-new');
  const importer = useRouteOverlay('member-import');
  const edit = useMemberEditModal();
  const [search, setSearch] = useState('');
  const [filters, setFilters] = useState<Omit<MemberFilters, 'q'>>({});
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [failures, setFailures] = useState<BulkResult['results']>([]);
  const [problem, setProblem] = useState<unknown>(null);
  const [exporting, setExporting] = useState(false);

  const debounced = useDebouncedValue(search.trim(), 300);
  const all: MemberFilters = { ...filters, q: debounced.length >= 2 ? debounced : undefined };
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
  const set = (key: keyof MemberFilters) => (value: string) =>
    setFilters({ ...filters, [key]: value === ALL ? undefined : value });
  const filtered = Boolean(search || filters.status || filters.pole || filters.site);
  const canBulk = can(Permissions.membersUpdate) || can(Permissions.membersDelete);

  async function onExport() {
    setExporting(true);
    setProblem(null);
    try {
      saveDownload(await exportMembersCsv(all));
    } catch (err) {
      setProblem(err);
    } finally {
      setExporting(false);
    }
  }

  const columns: Column<Member>[] = [
    {
      id: 'name',
      header: t('members.fields.name'),
      isRowHeader: true,
      cell: (m) => (
        <span className="flex flex-wrap items-center gap-2">
          <span className="max-w-40 truncate sm:max-w-64">{memberName(m)}</span>
          {m.deleted_at && <StatusBadge tone="error">{t('members.departed')}</StatusBadge>}
        </span>
      ),
    },
    {
      id: 'email',
      header: t('members.fields.workspaceEmail'),
      hideBelow: 'md',
      cell: (m) => m.workspace_email,
    },
    {
      id: 'status',
      header: t('members.fields.status'),
      hideBelow: 'sm',
      cell: (m) => (
        <StatusBadge tone="brand">
          {statusLabel(statuses.data, m.status, i18n.language)}
        </StatusBadge>
      ),
    },
    {
      id: 'poles',
      header: t('members.fields.poles'),
      hideBelow: 'lg',
      cell: (m) => (m.poles ?? []).map((p) => t(`members.poles.${p}`)).join(', '),
    },
    {
      id: 'sites',
      header: t('members.fields.sites'),
      hideBelow: 'xl',
      cell: (m) => siteNames(sites.data, m.site_ids),
    },
  ];
  const options = (items: { id: string; label: string }[]) => [
    { id: ALL, label: t('members.filters.all') },
    ...items,
  ];

  return (
    <section aria-labelledby="members-title" data-ui>
      <PageHeader
        titleId="members-title"
        title={t('members.title')}
        actions={
          <>
            {can(Permissions.membersExport) && (
              <Button
                color="secondary"
                iconLeading={Download01}
                onPress={onExport}
                isLoading={exporting}
                showTextWhileLoading
              >
                {exporting ? t('members.exporting') : t('members.export')}
              </Button>
            )}
            {can(Permissions.membersCreate) && (
              <>
                <Button color="secondary" iconLeading={Upload01} onPress={() => importer.open()}>
                  {t('members.import.open')}
                </Button>
                <Button iconLeading={Plus} onPress={() => create.open()}>
                  {t('members.create')}
                </Button>
              </>
            )}
          </>
        }
      />
      <FilterBar
        search={{
          value: search,
          onChange: setSearch,
          label: t('members.searchLabel'),
          placeholder: t('members.searchPlaceholder'),
          count: query.data?.items.length,
        }}
        onReset={
          filtered
            ? () => {
                setSearch('');
                setFilters({ include_deleted: filters.include_deleted });
              }
            : undefined
        }
      >
        <SelectField
          label={t('members.fields.status')}
          value={filters.status ?? ALL}
          onChange={set('status')}
          options={options(
            (statuses.data ?? []).map((s) => ({
              id: s.key,
              label: statusLabel(statuses.data, s.key, i18n.language),
            })),
          )}
        />
        <SelectField
          label={t('members.fields.pole')}
          value={filters.pole ?? ALL}
          onChange={set('pole')}
          options={options(POLES.map((p) => ({ id: p, label: t(`members.poles.${p}`) })))}
        />
        <SelectField
          label={t('members.fields.site')}
          value={filters.site ?? ALL}
          onChange={set('site')}
          options={options((sites.data ?? []).map((s) => ({ id: s.id, label: s.name })))}
        />
        {can(Permissions.membersDelete) && (
          <ToggleField
            className="sm:!w-auto self-center"
            label={t('members.filters.includeDeleted')}
            checked={Boolean(filters.include_deleted)}
            onChange={(on) => setFilters({ ...filters, include_deleted: on || undefined })}
          />
        )}
      </FilterBar>
      {problem ? (
        <div className="mb-4">
          <ProblemAlert error={problem} />
        </div>
      ) : null}
      {failures.length > 0 && (
        <BulkFailures failures={failures} onDismiss={() => setFailures([])} />
      )}
      <DataTable
        label={t('members.title')}
        columns={columns}
        rows={query.data?.items}
        getRowId={(m) => m.id}
        isLoading={query.isPending}
        error={query.error}
        onRetry={() => query.refetch()}
        empty={<EmptyState compact title={t('members.empty')} />}
        onRowAction={(m) => panel.open({ id: m.id })}
        rowActions={(m) => [
          { id: 'open', label: t('members.openProfile'), onAction: () => panel.open({ id: m.id }) },
          ...(can(Permissions.membersUpdate) && !m.erased
            ? [{ id: 'edit', label: t('common.edit'), onAction: () => edit.open({ member: m.id }) }]
            : []),
        ]}
        selectedIds={canBulk ? selected : undefined}
        onSelectionChange={canBulk ? setSelected : undefined}
        bulkActions={(ids) => (
          <BulkActions
            ids={[...ids]}
            onDone={(failed) => {
              setProblem(null);
              setFailures(failed);
              setSelected(new Set(failed.map((f) => f.id)));
            }}
            onError={setProblem}
          />
        )}
        pagination={pager.props(query.data?.next_cursor)}
      />
      <MemberPanel />
      {can(Permissions.membersCreate) && create.isOpen && (
        <MemberCreateModal
          onClose={create.close}
          onOpenMember={(id) => panel.open({ id, modal: undefined }, { replace: true })}
        />
      )}
      {can(Permissions.membersCreate) && importer.isOpen && (
        <ImportWizard onClose={importer.close} />
      )}
      {edit.isOpen && edit.id && (
        <MemberEditModal key={edit.id} memberId={edit.id} onClose={edit.close} />
      )}
    </section>
  );
}

function BulkFailures({
  failures,
  onDismiss,
}: {
  failures: BulkResult['results'];
  onDismiss: () => void;
}) {
  const { t } = useTranslation();
  return (
    <div
      role="alert"
      className="mb-4 flex flex-col gap-2 rounded-xl bg-warning-primary p-4 text-sm ring-1 ring-warning_subtle sm:flex-row sm:items-start"
    >
      <div className="min-w-0 flex-1">
        <p className="font-semibold text-primary">
          {t('members.bulk.failures', { count: failures.length })}
        </p>
        <ul className="mt-1 list-disc pl-5 text-secondary">
          {failures.map((f) => (
            <li key={f.id}>
              <code>{f.id}</code> :{' '}
              {t(`problem.${f.error}` as 'problem.generic', { defaultValue: f.error ?? '' })}
            </li>
          ))}
        </ul>
      </div>
      <Button color="link-gray" size="sm" onPress={onDismiss}>
        {t('common.close')}
      </Button>
    </div>
  );
}
