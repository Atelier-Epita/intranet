import { useQuery } from '@tanstack/react-query';
import { listSites } from '../../api/authz';
import { listStatuses, listTrainingTypes } from '../../api/members';
import type { Member, Status } from '../../api/memberTypes';
import type { Site } from '../../api/types';

/** Query keys of the members module. */
export const memberKeys = {
  all: ['members'] as const,
  lists: () => ['members', 'list'] as const,
  detail: (id: string) => ['members', 'detail', id] as const,
  sub: (id: string, kind: string) => ['members', 'detail', id, kind] as const,
  me: () => ['members', 'me'] as const,
  statuses: () => ['members', 'statuses'] as const,
  trainingTypes: () => ['members', 'training-types'] as const,
};

export const siteKeys = { all: ['settings', 'sites'] as const };

/** Statuses (first 200, sorted by position); used by filters and forms. */
export function useStatuses() {
  return useQuery({
    queryKey: memberKeys.statuses(),
    queryFn: ({ signal }) => listStatuses({ limit: 200 }, signal),
    select: (page) => [...page.items].sort((a, b) => a.position - b.position),
    staleTime: 5 * 60_000,
  });
}

export function useSites() {
  return useQuery({
    queryKey: siteKeys.all,
    queryFn: ({ signal }) => listSites({ limit: 200 }, signal),
    select: (page) => page.items,
    staleTime: 5 * 60_000,
  });
}

export function useTrainingTypes() {
  return useQuery({
    queryKey: memberKeys.trainingTypes(),
    queryFn: ({ signal }) => listTrainingTypes({ limit: 200 }, signal),
    select: (page) => page.items,
    staleTime: 5 * 60_000,
  });
}

/** Label of a status key in the current language (falls back to the key). */
export function statusLabel(statuses: Status[] | undefined, key: string, lang: string): string {
  const status = statuses?.find((s) => s.key === key);
  if (!status) return key;
  return lang === 'en' && status.label_en ? status.label_en : status.label;
}

/** Display name of a member (falls back to first and last names). */
export function memberName(m: Pick<Member, 'display_name' | 'first_name' | 'last_name'>): string {
  return m.display_name || `${m.first_name} ${m.last_name}`.trim();
}

/** Comma-separated names of the given sites (IDs when unknown). */
export function siteNames(sites: Site[] | undefined, ids: readonly string[] | undefined): string {
  return (ids ?? []).map((id) => sites?.find((s) => s.id === id)?.name ?? id).join(', ');
}
