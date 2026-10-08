import { useQuery } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { getProject } from '../../api/projects';
import type { Project } from '../../api/projectTypes';
import { QueryState } from '../../app/QueryState';
import { useSession } from '../../app/SessionContext';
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
import { ProductsTab } from './ProductsTab';
import { capable, projectKeys, projectStatusClass } from './queries';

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

/** Project page: header and one tab per aspect of the project. */
export function ProjectDetailPage({ projectId }: { projectId: string }) {
  const { t } = useTranslation();
  const query = useQuery({
    queryKey: projectKeys.detail(projectId),
    queryFn: ({ signal }) => getProject(projectId, signal),
  });
  return (
    <section aria-labelledby="project-title">
      <p>
        <Link to="/app/projects">{t('projects.backToList')}</Link>
      </p>
      <QueryState query={query} lines={8}>
        {(project) => <ProjectView project={project} />}
      </QueryState>
    </section>
  );
}

type Can = (permission?: string) => boolean;

function ProjectView({ project }: { project: Project }) {
  const { t } = useTranslation();
  const { can } = useSession();
  const [tab, setTab] = useState<ProjectTab>('overview');
  const tabs: TabItem<ProjectTab>[] = projectTabs(project, can).map((key) => ({
    key,
    label: t(`projects.tabs.${key}`),
  }));
  const active = tabs.some((x) => x.key === tab) ? tab : 'overview';
  const prefix = `project-${project.id}`;
  return (
    <>
      <div className="page-header">
        <h1 id="project-title">{project.name}</h1>
        <span className={projectStatusClass(project.status)}>
          {t(`projects.statuses.${project.status}`)}
        </span>
      </div>
      <Tabs
        label={t('projects.tabs.label')}
        tabs={tabs}
        value={active}
        onChange={setTab}
        idPrefix={prefix}
      />
      <div {...tabPanelProps(prefix, active)}>
        {active === 'overview' && <OverviewTab project={project} />}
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
