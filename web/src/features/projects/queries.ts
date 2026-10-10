import type { Project, ProjectStatus } from '../../api/projectTypes';
import type { StatusTone } from '../../components/StatusBadge';

/** Query keys of the projects module. */
export const projectKeys = {
  all: ['projects'] as const,
  lists: () => ['projects', 'list'] as const,
  detail: (id: string) => ['projects', 'detail', id] as const,
  sub: (id: string, kind: string) => ['projects', 'detail', id, kind] as const,
  roles: (id: string) => ['projects', 'detail', id, 'roles'] as const,
  keys: (id: string) => ['projects', 'detail', id, 'api-keys'] as const,
};

/** Allowed status transitions (see services/projects/openapi.yaml). */
export const TRANSITIONS: Record<ProjectStatus, readonly ProjectStatus[]> = {
  draft: ['quoted', 'in_progress', 'cancelled'],
  quoted: ['draft', 'in_progress', 'cancelled'],
  in_progress: ['delivered', 'cancelled'],
  delivered: ['invoiced', 'closed', 'cancelled'],
  invoiced: ['closed', 'cancelled'],
  closed: [],
  cancelled: [],
};

/** Statuses reachable from a project status. */
export function nextStatuses(status: ProjectStatus): readonly ProjectStatus[] {
  return TRANSITIONS[status] ?? [];
}

const STATUS_TONES: Record<ProjectStatus, StatusTone> = {
  draft: 'gray',
  quoted: 'blue',
  in_progress: 'brand',
  delivered: 'success',
  invoiced: 'success',
  closed: 'gray',
  cancelled: 'error',
};

/** Badge tone of a project status. */
export function projectStatusTone(status: ProjectStatus): StatusTone {
  return STATUS_TONES[status] ?? 'gray';
}

/** Formats an amount in euro cents for the given language. */
export function formatCents(cents: number, lang: string): string {
  return new Intl.NumberFormat(lang, { style: 'currency', currency: 'EUR' }).format(cents / 100);
}

/** Parses a user-entered euro amount ("12,50", "-3") into cents; undefined when invalid. */
export function parseEuros(value: string): number | undefined {
  const s = value.trim().replace(/\s/g, '').replace(',', '.');
  if (!/^-?\d+(\.\d{1,2})?$/.test(s)) return undefined;
  return Math.round(Number(s) * 100);
}

/** Parses comma separated tags (trimmed, de-duplicated, empty ones dropped). */
export function parseTags(value: string): string[] {
  return [
    ...new Set(
      value
        .split(',')
        .map((t) => t.trim())
        .filter(Boolean),
    ),
  ];
}

/** True when the caller holds a capability on the project. */
export function capable(
  project: Pick<Project, 'capabilities'>,
  key: keyof NonNullable<Project['capabilities']>,
) {
  return project.capabilities?.[key] === true;
}
