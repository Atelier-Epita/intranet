import { type QueryClient, useQuery } from '@tanstack/react-query';
import { listDirectoryRoles } from '../../api/authz';
import { ApiError } from '../../api/client';
import { getEvent } from '../../api/events';
import type { CalEvent } from '../../api/eventTypes';
import type { Me } from '../../api/types';
import { Permissions } from '../../lib/permissions';

/** Query keys of the events module. */
export const eventKeys = {
  all: ['events'] as const,
  occurrences: () => ['events', 'occurrences'] as const,
  detail: (id: string) => ['events', 'detail', id] as const,
  token: () => ['events', 'calendar-token'] as const,
};

const DIRECTORY_STALE = 5 * 60_000;

/** Role names readable by any member: global roles, or the roles of `projectId` when set. */
export function useDirectoryRoles(projectId?: string, enabled = true) {
  return useQuery({
    queryKey: ['authz', 'directory', 'roles', projectId ?? 'global'],
    queryFn: ({ signal }) => listDirectoryRoles({ projectId, limit: 200 }, signal),
    select: (page) => page.items,
    enabled,
    staleTime: DIRECTORY_STALE,
    retry: false,
  });
}

export function useEvent(id: string) {
  return useQuery({
    queryKey: eventKeys.detail(id),
    queryFn: ({ signal }) => getEvent(id, signal),
  });
}

/** Whether `err` is a 409 (stale version or concurrent modification). */
export function isConflict(err: unknown): boolean {
  return err instanceof ApiError && err.status === 409;
}

/**
 * Handles a 409 on an event write (stale version): reloads the event so the caller shows the
 * latest version. Returns whether `err` was a conflict.
 */
export function refetchOnConflict(client: QueryClient, eventId: string, err: unknown): boolean {
  if (!isConflict(err)) return false;
  void client.invalidateQueries({ queryKey: eventKeys.detail(eventId) });
  return true;
}

/** Planning views. */
export const VIEWS = ['agenda', 'semaine'] as const;
export type PlanningView = (typeof VIEWS)[number];

/** Number of days of each planning view. */
export const VIEW_DAYS: Record<PlanningView, number> = { agenda: 5, semaine: 7 };

/** Monday (YYYY-MM-DD) of the week containing `day`. */
export function weekStart(day: string): string {
  const d = new Date(`${day}T12:00:00Z`);
  const offset = (d.getUTCDay() + 6) % 7;
  return new Date(d.getTime() - offset * 86_400_000).toISOString().slice(0, 10);
}

/** Event ID of an occurrence ID (`<event>:<unix start>` for recurring events). */
export function eventIdOf(occurrenceId: string): string {
  return occurrenceId.split(':')[0] ?? occurrenceId;
}

type Check = (permission?: string) => boolean;

/** Who may edit or delete an event: its creator, managers, or elevated managers in admin mode. */
export function eventRights(event: CalEvent, me: Me, can: Check, adminMode: boolean) {
  const own = !event.busy && event.created_by === me.id;
  const elevated = adminMode && can(Permissions.eventsManageAll);
  return {
    edit: !event.busy && (own || can(Permissions.eventsUpdate) || elevated),
    remove: !event.busy && (own || can(Permissions.eventsDelete) || elevated),
  };
}
