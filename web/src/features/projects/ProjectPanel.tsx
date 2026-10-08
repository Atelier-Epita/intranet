import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { getProject } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
import { AppSlideout } from '../../components/overlay/AppSlideout';
import { StatusBadge } from '../../components/StatusBadge';
import { type TabItem, Tabs, tabPanelProps } from '../../components/Tabs';
import { canSeeTreasury } from '../finance/access';
import { ProjectTreasuryTab } from '../finance/ProjectTreasuryTab';
import { ApiKeysTab } from './ApiKeysTab';
import { CostsTab } from './CostsTab';
import { EventsTab } from './EventsTab';
import { FilesTab } from './FilesTab';
import { InventoryTab } from './InventoryTab';
import { MembersTab } from './MembersTab';
import { NeedsTab } from './NeedsTab';
import { OverviewTab } from './OverviewTab';
import { useProjectPanel } from './overlays';
import { ProductsTab } from './ProductsTab';
import { capable, projectKeys, projectStatusTone } from './queries';

export type ProjectTab =
  | 'overview'
  | 'needs'
  | 'products'
  | 'costs'
  | 'treasury'
  | 'files'
  | 'events'
  | 'inventory'
  | 'members'
  | 'keys';

type Can = (permission?: string) => boolean;

/**
 * Tabs shown for a project; files, members and keys depend on the caller's capabilities, the
 * treasury on its finance permissions.
 */
export function projectTabs(project: Project, can: Can = () => false): ProjectTab[] {
  return [
    'overview',
    'needs',
    'products',
    'costs',
    ...(canSeeTreasury(can) ? (['treasury'] as const) : []),
    ...(capable(project, 'files_read') ? (['files'] as const) : []),
    'events',
    'inventory',
    ...(capable(project, 'manage_roles') ? (['members'] as const) : []),
    ...(capable(project, 'manage_api_keys') ? (['keys'] as const) : []),
  ];
}

/** Project slide-out (`?panel=project&id=…&tab=…`): header and one tab per aspect. */
export function ProjectPanel() {
  const { t } = useTranslation();
  const panel = useProjectPanel();
  const id = panel.id ?? '';
  const query = useQuery({
    queryKey: projectKeys.detail(id),
    queryFn: ({ signal }) => getProject(id, signal),
    enabled: panel.isOpen && id !== '',
  });
  const project = query.data;
  return (
    <AppSlideout
      isOpen={panel.isOpen && id !== ''}
      onOpenChange={panel.onOpenChange}
      size="lg"
      title={project?.name ?? t('projects.detailTitle')}
      description={
        project && (
          <StatusBadge tone={projectStatusTone(project.status)}>
            {t(`projects.statuses.${project.status}`)}
          </StatusBadge>
        )
      }
    >
      <QueryState query={query} lines={8}>
        {(p) => (
          <ProjectTabs
            project={p}
            tab={panel.get('tab')}
            onTab={(tab) => panel.open({ id: p.id, tab }, { replace: true })}
            onDeleted={panel.close}
          />
        )}
      </QueryState>
    </AppSlideout>
  );
}

interface ProjectTabsProps {
  project: Project;
  tab?: string;
  onTab: (tab: ProjectTab) => void;
  onDeleted: () => void;
}

function ProjectTabs({ project, tab, onTab, onDeleted }: ProjectTabsProps) {
  const { t } = useTranslation();
  const { can } = useSession();
  const tabs: TabItem<ProjectTab>[] = projectTabs(project, can).map((key) => ({
    key,
    label: t(`projects.tabs.${key}`),
  }));
  const active = tabs.find((x) => x.key === tab)?.key ?? 'overview';
  const prefix = `project-${project.id}`;
  return (
    <>
      <Tabs
        label={t('projects.tabs.label')}
        tabs={tabs}
        value={active}
        onChange={onTab}
        idPrefix={prefix}
      />
      <div {...tabPanelProps(prefix, active)} className="outline-hidden">
        {active === 'overview' && <OverviewTab project={project} onDeleted={onDeleted} />}
        {active === 'needs' && <NeedsTab project={project} />}
        {active === 'products' && <ProductsTab project={project} />}
        {active === 'costs' && <CostsTab project={project} />}
        {active === 'treasury' && (
          <div className="legacy-flow">
            <ProjectTreasuryTab projectId={project.id} />
          </div>
        )}
        {active === 'files' && <FilesTab project={project} />}
        {active === 'events' && <EventsTab project={project} />}
        {active === 'inventory' && <InventoryTab project={project} />}
        {active === 'members' && <MembersTab project={project} />}
        {active === 'keys' && <ApiKeysTab project={project} />}
      </div>
    </>
  );
}
