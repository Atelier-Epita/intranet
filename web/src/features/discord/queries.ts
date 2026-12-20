import { useQuery } from '@tanstack/react-query';
import { getDiscordConfig } from '../../api/discord';
import type { Page, PageParams } from '../../api/types';
import { useRouteOverlay } from '../../components/overlay/useRouteOverlay';

export const discordKeys = {
  all: ['discord'] as const,
  config: ['discord', 'config'] as const,
  guilds: ['discord', 'guilds'] as const,
  guildList: (status: string, cursor?: string) => ['discord', 'guilds', status, cursor] as const,
  guild: (id: string) => ['discord', 'guild', id] as const,
  channels: (id: string) => ['discord', 'guild', id, 'channels'] as const,
  roles: (id: string) => ['discord', 'guild', id, 'roles'] as const,
  members: (id: string, query: string, cursor?: string) =>
    ['discord', 'guild', id, 'members', query, cursor] as const,
  mappings: (id: string) => ['discord', 'guild', id, 'mappings'] as const,
  events: (id: string, cursor?: string) => ['discord', 'guild', id, 'events', cursor] as const,
  link: ['discord', 'me', 'link'] as const,
};

/** Integration state (cached: it only changes with a deployment). */
export function useDiscordConfig() {
  return useQuery({
    queryKey: discordKeys.config,
    queryFn: ({ signal }) => getDiscordConfig(signal),
    staleTime: 5 * 60_000,
  });
}

/** Largest page the API accepts; guild roles and channels are bounded by Discord (≤ 500). */
const ALL_LIMIT = 100;
/** Stops runaway loops on a misbehaving cursor. */
const MAX_PAGES = 20;

/** Loads every page of a small list (guild roles, channels, mappings). */
export async function fetchAll<T>(
  load: (params: PageParams, signal?: AbortSignal) => Promise<Page<T>>,
  signal?: AbortSignal,
): Promise<T[]> {
  const items: T[] = [];
  let cursor: string | undefined;
  for (let i = 0; i < MAX_PAGES; i++) {
    const page = await load({ limit: ALL_LIMIT, cursor }, signal);
    items.push(...page.items);
    cursor = page.next_cursor;
    if (!cursor) break;
  }
  return items;
}

export const GUILD_TABS = ['settings', 'roles', 'channels', 'members', 'events'] as const;
export type GuildTab = (typeof GUILD_TABS)[number];

/** Guild slide-out: `?panel=guild&id=<guild>&tab=<tab>`. */
export function useGuildPanel() {
  return useRouteOverlay('guild', { param: 'panel', keys: ['tab'] });
}

/** Revoke confirmation over the list or the slide-out: `?modal=guild-revoke&item=<guild>`. */
export function useRevokeModal() {
  return useRouteOverlay('guild-revoke', { idKey: 'item' });
}

/** Role mapping editor: `?modal=role-mapping&item=<intranet role>`. */
export function useMappingModal() {
  return useRouteOverlay('role-mapping', { idKey: 'item' });
}

/** CSS colour of a Discord role colour integer; undefined for "no colour" (0). */
export function roleColor(color: number): string | undefined {
  if (!color) return undefined;
  return `#${color.toString(16).padStart(6, '0')}`;
}
