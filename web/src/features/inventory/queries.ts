import { useQuery } from '@tanstack/react-query';
import { getItem } from '../../api/inventory';
import { getLocation, listLocations, listLocationTypes } from '../../api/inventoryOps';
import type { Item } from '../../api/inventoryTypes';

/** Query keys of the inventory module. */
export const inventoryKeys = {
  all: ['inventory'] as const,
  lists: () => ['inventory', 'list'] as const,
  item: (id: string) => ['inventory', 'item', id] as const,
  sub: (id: string, kind: string) => ['inventory', 'item', id, kind] as const,
  locations: () => ['inventory', 'locations'] as const,
  children: (site: string, parent: string) => ['inventory', 'locations', site, parent] as const,
  location: (id: string) => ['inventory', 'locations', 'detail', id] as const,
  types: (site: string) => ['inventory', 'location-types', site] as const,
  settings: (site: string) => ['inventory', 'settings', site] as const,
};

/** URL overlays of the inventory page (`?modal=` / `?panel=`). */
export const InventoryOverlays = {
  item: 'item',
  create: 'item-new',
  edit: 'item-edit',
  import: 'import',
  locations: 'locations',
  location: 'location',
} as const;

/** Search params opening the details of an item on the inventory page. */
export function itemPanelSearch(id: string, tab?: string) {
  return { panel: InventoryOverlays.item, id, tab };
}

/** Search params opening a location and what belongs there on the inventory page. */
export function locationPanelSearch(id: string, tab?: string) {
  return { panel: InventoryOverlays.location, id, tab };
}

/** An item (detail cache shared by the details, the forms and the actions). */
export function useItem(id: string | undefined) {
  return useQuery({
    queryKey: inventoryKeys.item(id ?? ''),
    queryFn: ({ signal }) => getItem(id ?? '', signal),
    enabled: Boolean(id),
  });
}

/** Node types of a site, by order. */
export function useLocationTypes(site: string | undefined) {
  return useQuery({
    queryKey: inventoryKeys.types(site ?? ''),
    queryFn: ({ signal }) => listLocationTypes(site ?? '', signal),
    select: (page) => [...page.items].sort((a, b) => a.order - b.order),
    enabled: Boolean(site),
    staleTime: 5 * 60_000,
  });
}

/** Children of a node (`root` for the root nodes), first 200. */
export function useLocationChildren(site: string | undefined, parent: string, enabled = true) {
  return useQuery({
    queryKey: inventoryKeys.children(site ?? '', parent),
    queryFn: ({ signal }) => listLocations({ site, parent, limit: 200 }, signal),
    select: (page) => page.items,
    enabled: Boolean(site) && enabled,
  });
}

/** Every location inside a node, first 200 (names shown next to its items). */
export function useLocationsUnder(id: string) {
  return useQuery({
    queryKey: [...inventoryKeys.location(id), 'under'],
    queryFn: ({ signal }) => listLocations({ under: id, limit: 200 }, signal),
    select: (page) => page.items,
    staleTime: 60_000,
  });
}

/** A location with its ancestors (root first). */
export function useLocation(id: string | undefined) {
  return useQuery({
    queryKey: inventoryKeys.location(id ?? ''),
    queryFn: ({ signal }) => getLocation(id ?? '', signal),
    enabled: Boolean(id),
    staleTime: 60_000,
  });
}

/** Owner ARN of an item's files. */
export function itemArn(item: Pick<Item, 'id' | 'site_id'>): string {
  return `atl:inventory:${item.site_id}:item/${item.id}`;
}

/** Extra authz parents of an item's files (its project). */
export function itemParents(item: Pick<Item, 'site_id' | 'project_id'>): string[] | undefined {
  return item.project_id ? [`atl:projects:${item.site_id}:project/${item.project_id}`] : undefined;
}

/** Formats a quantity with its unit, e.g. "12,5 m". */
export function formatQuantity(value: number | undefined, unit: string, locale: string): string {
  if (value === undefined) return '—';
  return `${new Intl.NumberFormat(locale, { maximumFractionDigits: 3 }).format(value)} ${unit}`;
}

/** Splits a comma or `|` separated list typed by the user. */
export function splitList(value: string): string[] {
  return value
    .split(/[,|]/)
    .map((v) => v.trim())
    .filter(Boolean);
}
