import type { TFunction } from 'i18next';
import {
  PROJECT_MODULES,
  type Project,
  type ProjectModule,
  type ProjectPreset,
} from '../../api/projectTypes';

/** Modules a project may show: the production needs an order, or was there already. */
export function modulesFor(project: Pick<Project, 'order_id' | 'modules'>): ProjectModule[] {
  return PROJECT_MODULES.filter(
    (m) => m !== 'production' || Boolean(project.order_id) || project.modules.includes(m),
  );
}

/** Names of the modules, in order: "Besoins, Fichiers". */
export function moduleNames(t: TFunction, modules: readonly ProjectModule[]): string {
  return modules.map((m) => t(`projects.tabs.${m}`)).join(', ');
}

/** Moves the element at `from` to the place `to`. */
export function moveAt<T>(list: readonly T[], from: number, to: number): T[] {
  const moved = list[from];
  if (moved === undefined || to < 0 || to >= list.length) return [...list];
  return list.toSpliced(from, 1).toSpliced(to, 0, moved);
}

/** Preset selected at first: the default one, else the first. */
export const defaultPreset = (presets: readonly ProjectPreset[]) =>
  presets.find((p) => p.is_default) ?? presets[0];
