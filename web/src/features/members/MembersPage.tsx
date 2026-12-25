import { useMutation } from '@tanstack/react-query';
import { Button } from '@ui/base/buttons/button';
import { Download01, Plus, Upload01 } from '@untitledui/icons';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { exportMembersCsv, listMembers } from '../../api/members';
import type { BulkResult, Member, MemberFilters } from '../../api/memberTypes';
import { ProblemAlert } from '../../app/ProblemAlert';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { ToggleField } from '../../components/form/fields';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { StatusBadge } from '../../components/StatusBadge';
import { saveDownload } from '../../lib/download';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useUrlFilters, useUrlSearch, useUrlSort } from '../../lib/useUrlFilters';
import { FilterSelect } from '../common/FilterSelect';
import { SiteField } from '../common/SiteField';
import { BulkActions } from './BulkActions';
import { ImportWizard } from './ImportWizard';
import { MemberCreateModal } from './MemberCreateModal';
import { MemberEditModal } from './MemberEditModal';
import { MemberPanel } from './MemberPanel';
import { useMemberEditModal, useMemberPanel } from './overlays';
import {
  memberKeys,
  memberName,
  siteNames,
  usePoleOptions,
  useSites,
  useStatusLabel,
  useStatusOptions,
} from './queries';

const FILTER_KEYS = ['status', 'pole', 'site', 'include_deleted'] as const;

/** Members list: narrowed search, filters, bulk actions, CSV export and import. */
export function MembersPage() {
  const { t } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const statusLabel = useStatusLabel();
  const statuses = useStatusOptions();
  const poles = usePoleOptions();
  const sites = useSites();
  const panel = useMemberPanel();
  const create = useRouteOverlay('member-new');
  const importer = useRouteOverlay('member-import');
  const edit = useMemberEditModal();
  const { text: search, setText: setSearch, q } = useUrlSearch();
  const [filters, setFilters] = useUrlFilters<Omit<MemberFilters, 'q'>>(FILTER_KEYS);
  const sort = useUrlSort('name');
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [failures, setFailures] = useState<BulkResult['results']>([]);
  const [problem, setProblem] = useState<unknown>(null);

  const all: MemberFilters = { ...filters, q };
  const resetKey = JSON.stringify(all);
  const [selectionKey, setSelectionKey] = useState(resetKey);
  if (selectionKey !== resetKey) {
    setSelectionKey(resetKey);
    setSelected(new Set());
  }
  const list = usePagedList(
    [...memberKeys.lists(), adminMode],
    { ...all, sort: sort.order },
    listMembers,
  );
  const set = (key: 'status' | 'pole' | 'site') => (value: string) =>
    setFilters({ ...filters, [key]: value });
  const filtered = Boolean(search || filters.status || filters.pole || filters.site);
  const canBulk = can(Permissions.membersUpdate) || can(Permissions.membersDelete);

  const download = useMutation({
    mutationFn: () => exportMembersCsv(all),
    onMutate: () => setProblem(null),
    onSuccess: saveDownload,
    onError: setProblem,
  });

  const columns: Column<Member>[] = [
    {
      id: 'name',
      sortable: true,
      header: t('members.fields.name'),
      isRowHeader: true,
      cell: (m) => (
        <span className="flex flex-wrap items-center gap-2">
          <span className="max-w-[max(10rem,30cqi)] truncate">{memberName(m)}</span>
          {m.deleted_at && <StatusBadge tone="error">{t('members.departed')}</StatusBadge>}
        </span>
      ),
    },
    {
      id: 'email',
      sortable: true,
      header: t('members.fields.workspaceEmail'),
      hideBelow: 'md',
      cell: (m) => m.workspace_email,
    },
    {
      id: 'status',
      sortable: true,
      header: t('members.fields.status'),
      hideBelow: 'sm',
      cell: (m) => <StatusBadge tone="brand">{statusLabel(m.status)}</StatusBadge>,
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
                onPress={() => download.mutate()}
                isLoading={download.isPending}
                showTextWhileLoading
              >
                {download.isPending ? t('members.exporting') : t('members.export')}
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
          count: list.query.data?.items.length,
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
        <FilterSelect
          label={t('members.fields.status')}
          value={filters.status ?? ''}
          onChange={set('status')}
          options={statuses}
        />
        <FilterSelect
          label={t('members.fields.pole')}
          value={filters.pole ?? ''}
          onChange={set('pole')}
          options={poles}
        />
        <SiteField allowAll value={filters.site ?? ''} onChange={set('site')} />
        {can(Permissions.membersDelete) && (
          <ToggleField
            className="self-center sm:!w-auto"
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
        {...list}
        {...sort.table}
        getRowId={(m) => m.id}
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
      className="bg-warning-primary ring-warning_subtle mb-4 flex flex-col gap-2 rounded-xl p-4 text-sm ring-1 @md:flex-row @md:items-start"
    >
      <div className="min-w-0 flex-1">
        <p className="text-primary font-semibold">
          {t('members.bulk.failures', { count: failures.length })}
        </p>
        <ul className="text-secondary mt-1 list-disc pl-5">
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
