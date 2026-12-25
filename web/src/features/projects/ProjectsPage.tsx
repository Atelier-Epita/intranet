import { Button } from '@ui/base/buttons/button';
import { cx } from '@ui/utils/cx';
import { LayoutAlt01, Plus } from '@untitledui/icons';
import { useTranslation } from 'react-i18next';
import { listProjects } from '../../api/projects';
import { PROJECT_STATUSES, type Project, type ProjectFilters } from '../../api/projectTypes';
import { useSession } from '../../app/SessionContext';
import { useAdminMode } from '../../app/useAdminMode';
import { type Column, DataTable } from '../../components/data-table/DataTable';
import { EmptyState } from '../../components/EmptyState';
import { FilterBar } from '../../components/FilterBar';
import { TextInput } from '../../components/form/fields';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { PageHeader } from '../../components/PageHeader';
import { StatusBadge } from '../../components/StatusBadge';
import { formatDateTime } from '../../lib/dates';
import { Permissions } from '../../lib/permissions';
import { usePagedList } from '../../lib/usePagedList';
import { useStacked } from '../../lib/useStacked';
import {
  useTextDraft,
  useUrlChoice,
  useUrlFilter,
  useUrlSearch,
  useUrlSort,
} from '../../lib/useUrlFilters';
import { FilterSelect } from '../common/FilterSelect';
import { SiteField, useSiteName } from '../common/SiteField';
import { useProjectEditModal, useProjectPanel } from './overlays';
import { ProjectFormModal } from './ProjectFormModal';
import { ProjectPanel } from './ProjectPanel';
import { PresetsModal, usePresetsModal } from './presets/PresetsModal';
import { capable, projectKeys, projectStatusTone } from './queries';

const SCOPES = ['mine', 'all'] as const;
type Scope = (typeof SCOPES)[number];

/** Projects visible to the caller: mine / all, status, site, tag and search filters. */
export function ProjectsPage() {
  const { t, i18n } = useTranslation();
  const { can } = useSession();
  const [adminMode] = useAdminMode();
  const siteName = useSiteName();
  const panel = useProjectPanel();
  const create = useRouteOverlay('project-new');
  const edit = useProjectEditModal();
  const editing = useStacked(edit.isOpen);
  const presets = usePresetsModal();
  const [scope, setScope] = useUrlChoice('scope', SCOPES, 'mine');
  const mine = scope === 'mine';
  const [status, setStatus] = useUrlFilter('status');
  const [site, setSite] = useUrlFilter('site');
  const [tag, setTag] = useUrlFilter('tag');
  const [tagText, setTagText] = useTextDraft(tag, setTag);
  const sort = useUrlSort('-updated');
  const { text: search, setText: setSearch, q } = useUrlSearch();

  const filters = {
    mine,
    status,
    site,
    tag,
    q,
    sort: sort.order,
  };
  const list = usePagedList(
    [...projectKeys.lists(), adminMode],
    filters as ProjectFilters,
    listProjects,
  );
  const canCreate = can(Permissions.projectsCreate);
  const filtered = Boolean(status || site || tagText || search);

  const columns: Column<Project>[] = [
    {
      id: 'name',
      sortable: true,
      header: t('projects.fields.name'),
      isRowHeader: true,
      cell: (p) => <span className="block max-w-[max(9rem,30cqi)] truncate">{p.name}</span>,
    },
    {
      id: 'status',
      sortable: true,
      header: t('projects.fields.status'),
      cell: (p) => (
        <StatusBadge tone={projectStatusTone(p.status)}>
          {t(`projects.statuses.${p.status}`)}
        </StatusBadge>
      ),
    },
    {
      id: 'site',
      sortable: true,
      header: t('projects.fields.site'),
      hideBelow: 'sm',
      cell: (p) => siteName(p.site_id),
    },
    {
      id: 'tags',
      header: t('projects.fields.tags'),
      hideBelow: 'md',
      cell: (p) => (
        <span className="flex flex-wrap gap-1">
          {p.tags.map((tg) => (
            <StatusBadge key={tg} dot={false}>
              {tg}
            </StatusBadge>
          ))}
        </span>
      ),
    },
    {
      id: 'updated',
      sortable: true,
      header: t('projects.fields.updatedAt'),
      hideBelow: 'lg',
      cell: (p) => formatDateTime(p.updated_at, i18n.language),
    },
  ];

  return (
    <section aria-labelledby="projects-title" data-ui>
      <PageHeader
        titleId="projects-title"
        title={t('projects.title')}
        actions={
          <>
            <ScopeToggle value={scope} onChange={setScope} />
            {can(Permissions.projectPresetManage) && (
              <Button
                iconLeading={LayoutAlt01}
                color="secondary"
                size="md"
                onPress={() => presets.open()}
              >
                {t('projects.presets.title')}
              </Button>
            )}
            {canCreate && (
              <Button iconLeading={Plus} size="md" onPress={() => create.open()}>
                {t('projects.create')}
              </Button>
            )}
          </>
        }
      />
      <FilterBar
        search={{
          value: search,
          onChange: setSearch,
          label: t('projects.searchLabel'),
          placeholder: t('projects.searchPlaceholder'),
          count: list.query.data?.items.length,
        }}
        onReset={
          filtered
            ? () => {
                setStatus('');
                setSite('');
                setTagText('');
                setSearch('');
              }
            : undefined
        }
      >
        <FilterSelect
          label={t('projects.fields.status')}
          value={status}
          onChange={setStatus}
          options={PROJECT_STATUSES.map((s) => ({ id: s, label: t(`projects.statuses.${s}`) }))}
        />
        <SiteField allowAll value={site} onChange={setSite} />
        <TextInput label={t('projects.fields.tag')} value={tagText} onChange={setTagText} />
      </FilterBar>
      <DataTable
        label={t('projects.title')}
        columns={columns}
        {...list}
        {...sort.table}
        getRowId={(p) => p.id}
        empty={<EmptyState compact title={t('projects.empty')} />}
        onRowAction={(p) => panel.open({ id: p.id })}
        rowActions={(p) => [
          { id: 'open', label: t('projects.open'), onAction: () => panel.open({ id: p.id }) },
          ...(capable(p, 'update')
            ? [
                {
                  id: 'edit',
                  label: t('common.edit'),
                  onAction: () => edit.open({ project: p.id }),
                },
              ]
            : []),
        ]}
      />
      <ProjectPanel />
      <PresetsModal />
      {canCreate && create.isOpen && (
        <ProjectFormModal
          onClose={create.close}
          onSaved={(saved) => panel.open({ id: saved.id, modal: undefined }, { replace: true })}
        />
      )}
      {editing && edit.id && (
        <ProjectFormModal
          key={edit.id}
          projectId={edit.id}
          onClose={edit.close}
          onSaved={edit.close}
        />
      )}
    </section>
  );
}

/** "My projects" / "All" segmented switch. */
function ScopeToggle({ value, onChange }: { value: Scope; onChange: (scope: Scope) => void }) {
  const { t } = useTranslation();
  return (
    <fieldset className="ring-primary flex rounded-lg p-0.5 ring-1 ring-inset">
      <legend className="sr-only">{t('projects.scope.label')}</legend>
      {SCOPES.map((s) => (
        <button
          key={s}
          type="button"
          aria-pressed={value === s}
          onClick={() => onChange(s)}
          className={cx(
            'touch-target outline-focus-ring relative min-h-9 cursor-pointer rounded-md px-3 text-sm font-semibold focus-visible:outline-2',
            value === s
              ? 'bg-brand-solid text-black shadow-xs'
              : 'text-quaternary hover:text-secondary',
          )}
        >
          {t(`projects.scope.${s}`)}
        </button>
      ))}
    </fieldset>
  );
}
