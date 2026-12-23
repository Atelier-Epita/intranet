import { type QueryClient, useQuery } from '@tanstack/react-query';
import { getProduction } from '../../../api/projectProduction';
import type { ItemFilters } from '../../../api/projectProductionTypes';

/** Query keys of the production of projects. */
export const productionKeys = {
  project: (id: string) => ['projects', 'production', id] as const,
  overview: (id: string) => ['projects', 'production', id, 'overview'] as const,
  items: (id: string, source: string) => ['projects', 'production', id, 'items', source] as const,
  tasks: (id: string) => ['projects', 'production', id, 'tasks'] as const,
  designs: (id: string) => ['projects', 'production', id, 'designs'] as const,
  labels: (id: string, filters: ItemFilters) =>
    ['projects', 'production', id, 'labels', filters] as const,
  allItems: () => ['projects', 'items'] as const,
  item: (id: string) => ['projects', 'items', id] as const,
  history: (id: string) => ['projects', 'items', id, 'history'] as const,
  label: (id: string, template: string) => ['projects', 'items', id, 'label', template] as const,
};

/** Dashboard of a project, refreshed while it is shown: several people work at the same time. */
export function useProduction(project: string, enabled = true) {
  return useQuery({
    queryKey: productionKeys.overview(project),
    queryFn: ({ signal }) => getProduction(project, signal),
    enabled: enabled && project !== '',
    refetchInterval: 60_000,
  });
}

/** Reads again what a change of the production moved; resolves once the screen is up to date. */
export async function refreshProduction(client: QueryClient, project: string) {
  // The orders show the progress of their project.
  void client.invalidateQueries({ queryKey: ['sales', 'orders'] });
  void client.invalidateQueries({ queryKey: ['sales', 'dashboard'] });
  await Promise.all([
    client.invalidateQueries({ queryKey: productionKeys.project(project) }),
    client.invalidateQueries({ queryKey: productionKeys.allItems() }),
  ]);
}
