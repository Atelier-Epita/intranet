import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';
import { searchText } from '../../lib/searchText';

/** Search parameters of the projects page (list filters live in the page state). */
export interface ProjectsSearch {
  /** Project details (`project`), with its `id` and active `tab`. */
  panel?: 'project';
  id?: string;
  tab?: string;
  /** Modal on top of the list or of the details, see PROJECT_MODALS. */
  modal?: ProjectModal;
  /** Project of the `project-edit` modal. */
  project?: string;
  /** Sub-resource of a sub-form modal (`new` to create one). */
  sub?: string;
  /** Production item of the `production-item` modal. */
  item?: string;
  /** Short form over the windows, see PROJECT_DIALOGS, and what it is about. */
  dialog?: ProjectDialog;
  on?: string;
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
  'project-presets',
  'production-item',
] as const;
export type ProjectModal = (typeof PROJECT_MODALS)[number];

/** Dialogs of the production, about the target named by `on`. */
export const PRODUCTION_DIALOGS = [
  'production-status',
  'production-print',
  'production-group',
  'production-designs',
  'production-failure',
] as const;
export type ProductionDialog = (typeof PRODUCTION_DIALOGS)[number];

/** Short forms opened over the other windows (`?dialog=<name>&on=<target>`). */
export const PROJECT_DIALOGS = [...PRODUCTION_DIALOGS, 'preset-edit'] as const;
export type ProjectDialog = (typeof PROJECT_DIALOGS)[number];

/** Sub-form modals use `sub` so closing them keeps the `id` of the project details. */
export type SubFormModal = Exclude<
  ProjectModal,
  'project-new' | 'project-edit' | 'project-presets' | 'production-item'
>;

/** Project details: `?panel=project&id=<project>&tab=<tab>`. */
export function useProjectPanel() {
  return useRouteOverlay('project', { param: 'panel', keys: ['tab'] });
}

/** Project edition modal: `?modal=project-edit&project=<project>` (over the list or the panel). */
export function useProjectEditModal() {
  return useRouteOverlay('project-edit', { idKey: 'project' });
}

/** Sub-form modal of the project details: `?modal=<name>&sub=<id|new>`. */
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
    item: searchText(search.item),
    dialog: PROJECT_DIALOGS.find((d) => d === search.dialog),
    on: searchText(search.on),
  };
}

/** Address of a production item, in the production of its project. */
export function itemHref(item: { id: string; project_id: string }): string {
  const search = new URLSearchParams({
    panel: 'project',
    id: item.project_id,
    tab: 'production',
    modal: 'production-item',
    item: item.id,
  });
  return `/app/projects?${search}`;
}
