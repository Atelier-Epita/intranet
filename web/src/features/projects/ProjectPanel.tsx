import { useQuery } from '@tanstack/react-query';
import { useTranslation } from 'react-i18next';
import { getProject } from '../../api/projects';
import type { Project, ProjectModule } from '../../api/projectTypes';
import { useSession } from '../../app/SessionContext';
import { DocModal } from '../../components/overlay/DocModal';
import { StatusBadge } from '../../components/StatusBadge';
import { type TabItem, Tabs, tabPanelProps } from '../../components/Tabs';
import { Permissions } from '../../lib/permissions';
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
import { ItemModal } from './production/ItemModal';
import { ProductionProvider } from './production/ProductionContext';
import { ProductionDialogs } from './production/ProductionDialogs';
import { ProductionTab } from './production/ProductionTab';
import { capable, projectKeys, projectStatusTone } from './queries';

export type ProjectTab = 'overview' | ProjectModule | 'members' | 'keys';

type Can = (permission?: string) => boolean;

/** True when the caller may open a module of the project. */
function canOpen(module: ProjectModule, project: Project, can: Can, me?: string): boolean {
  if (module === 'treasury') return canSeeTreasury(can);
  if (module === 'files') return capable(project, 'files_read');
  if (module !== 'production') return true;
  return can(Permissions.projectItemRead) || (me !== undefined && project.member_ids.includes(me));
}

/**
 * Tabs shown for a project: the overview, its modules in their order, then the members and the
 * keys. Files, members and keys depend on the caller's capabilities, the treasury and the
 * production on its permissions.
 */
export function projectTabs(project: Project, can: Can = () => false, me?: string): ProjectTab[] {
  return [
    'overview',
    ...project.modules.filter((m) => canOpen(m, project, can, me)),
    ...(capable(project, 'manage_roles') ? (['members'] as const) : []),
    ...(capable(project, 'manage_api_keys') ? (['keys'] as const) : []),
  ];
}

/** Project details (`?panel=project&id=…&tab=…`): header and one tab per aspect. */
export function ProjectPanel() {
  const { t } = useTranslation();
  const panel = useProjectPanel();
  return (
    <ProductionProvider projectId={panel.id ?? ''}>
      <DocModal
        panel={panel}
        queryKey={projectKeys.detail}
        load={getProject}
        title={(p) => p?.name ?? t('projects.detailTitle')}
        status={(p) => (
          <StatusBadge tone={projectStatusTone(p.status)}>
            {t(`projects.statuses.${p.status}`)}
          </StatusBadge>
        )}
      >
        {(p) => (
          <ProjectTabs
            project={p}
            tab={panel.get('tab')}
            onTab={(tab) => panel.open({ id: p.id, tab }, { replace: true })}
            onDeleted={panel.close}
          />
        )}
      </DocModal>
      {/* Over the project, and still there when it cannot be read. */}
      <ItemModal />
      <ProductionWindows projectId={panel.id} />
    </ProductionProvider>
  );
}

/** Dialogs of the production, about the open project or an item of a project out of reach. */
function ProductionWindows({ projectId = '' }: { projectId?: string }) {
  const query = useQuery({
    queryKey: projectKeys.detail(projectId),
    queryFn: ({ signal }) => getProject(projectId, signal),
    enabled: projectId !== '',
  });
  if (!projectId) return null;
  const canBuy = query.data !== undefined && capable(query.data, 'edit_needs');
  return <ProductionDialogs project={projectId} canBuy={canBuy} />;
}

interface ProjectTabsProps {
  project: Project;
  tab?: string;
  onTab: (tab: ProjectTab) => void;
  onDeleted: () => void;
}

function ProjectTabs({ project, tab, onTab, onDeleted }: ProjectTabsProps) {
  const { t } = useTranslation();
  const { can, me } = useSession();
  const tabs: TabItem<ProjectTab>[] = projectTabs(project, can, me.id).map((key) => ({
    key,
    label: t(`projects.tabs.${key}`),
  }));
  const active = tabs.find((x) => x.key === (tab ?? project.default_module))?.key ?? 'overview';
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
        {active === 'production' && <ProductionTab project={project} />}
        {active === 'needs' && <NeedsTab project={project} />}
        {active === 'products' && <ProductsTab project={project} />}
        {active === 'costs' && <CostsTab project={project} />}
        {active === 'treasury' && <ProjectTreasuryTab projectId={project.id} />}
        {active === 'files' && <FilesTab project={project} />}
        {active === 'events' && <EventsTab project={project} />}
        {active === 'inventory' && <InventoryTab project={project} />}
        {active === 'members' && <MembersTab project={project} />}
        {active === 'keys' && <ApiKeysTab project={project} />}
      </div>
    </>
  );
}
