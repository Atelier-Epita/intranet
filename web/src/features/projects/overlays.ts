import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { searchText } from '../../lib/searchText';

/** Search parameters of the projects page (list filters live in the page state). */
export interface ProjectsSearch {
  /** Project slide-out (`project`), with its `id` and active `tab`. */
  panel?: 'project';
  id?: string;
  tab?: string;
  /** Modal on top of the list or of the slide-out, see PROJECT_MODALS. */
  modal?: ProjectModal;
  /** Project of the `project-edit` modal. */
  project?: string;
  /** Sub-resource of a sub-form modal (`new` to create one). */
  sub?: string;
}

/** Modal names of the projects page (`?modal=<name>`). */
export const PROJECT_MODALS = [
  'project-new',
  'project-edit',
  'project-need',
  'project-product',
  'project-cost',
  'project-role',
  'project-key',
] as const;
export type ProjectModal = (typeof PROJECT_MODALS)[number];

/** Sub-form modals use `sub` so closing them keeps the `id` of the project slide-out. */
export type SubFormModal = Exclude<ProjectModal, 'project-new' | 'project-edit'>;

/** Project slide-out: `?panel=project&id=<project>&tab=<tab>`. */
export function useProjectPanel() {
  return useRouteOverlay('project', { param: 'panel', keys: ['tab'] });
}

/** Project edition modal: `?modal=project-edit&project=<project>` (over the list or the panel). */
export function useProjectEditModal() {
  return useRouteOverlay('project-edit', { idKey: 'project' });
}

/** Sub-form modal of the project slide-out: `?modal=<name>&sub=<id|new>`. */
export function useSubForm(name: SubFormModal) {
  return useRouteOverlay(name, { idKey: 'sub' });
}

/** Parses the search parameters of the projects route. */
export function parseProjectsSearch(search: Record<string, unknown>): ProjectsSearch {
  return {
    panel: search.panel === 'project' ? 'project' : undefined,
    id: searchText(search.id),
    tab: searchText(search.tab),
    modal: PROJECT_MODALS.find((m) => m === search.modal),
    project: searchText(search.project),
    sub: searchText(search.sub),
  };
}
