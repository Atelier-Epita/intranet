import { type QueryClient, useQuery } from '@tanstack/react-query';
import { listDirectoryRoles } from '../../api/authz';
import { ApiError } from '../../api/client';
import { getEvent } from '../../api/events';
import type { CalEvent } from '../../api/eventTypes';
import type { Me } from '../../api/types';
import { Permissions } from '../../lib/permissions';

/** Query keys of the events module. */
export const eventKeys = {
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

export function useEvent(id: string, enabled = true) {
  return useQuery({
    queryKey: eventKeys.detail(id),
    queryFn: ({ signal }) => getEvent(id, signal),
    enabled: enabled && id !== '',
  });
}

/**
 * Handles a 409 on an event write (stale version): reloads the event so the caller shows the
 * latest version. Returns whether `err` was a conflict.
 */
export function refetchOnConflict(client: QueryClient, eventId: string, err: unknown): boolean {
  if (!(err instanceof ApiError && err.status === 409)) return false;
  void client.invalidateQueries({ queryKey: eventKeys.detail(eventId) });
  return true;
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
